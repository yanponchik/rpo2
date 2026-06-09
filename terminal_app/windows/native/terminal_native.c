#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <windows.h>

#include <nfc/nfc.h>

#define TERMINAL_MESSAGE_SIZE 256
#define TERMINAL_UID_SIZE 32
#define TERMINAL_CARD_NUMBER_SIZE 32
#define TERMINAL_OWNER_SIZE 64
#define TERMINAL_RAW_BLOCKS_SIZE 256
#define TRANSPORT_CARD_MAGIC "TCARD1"
#define TRANSPORT_CARD_MAGIC_SIZE 6

typedef struct TerminalCardResult {
  int status;
  int balance;
  int blocked;
  int initialized;
  int checksum_valid;
  int sector;
  int tariff_type;
  int transaction_counter;
  char uid[TERMINAL_UID_SIZE];
  char card_number[TERMINAL_CARD_NUMBER_SIZE];
  char owner_name[TERMINAL_OWNER_SIZE];
  char raw_blocks[TERMINAL_RAW_BLOCKS_SIZE];
  char message[TERMINAL_MESSAGE_SIZE];
} TerminalCardResult;

static uint8_t g_key_b[6] = {0xff, 0xff, 0xff, 0xff, 0xff, 0xff};
static int g_sector = 1;

typedef struct LibNfc {
  HMODULE handle;
  void (*init)(nfc_context** context);
  void (*exit)(nfc_context* context);
  size_t (*list_devices)(nfc_context* context, nfc_connstring connstrings[], size_t connstrings_len);
  nfc_device* (*open)(nfc_context* context, const nfc_connstring connstring);
  void (*close)(nfc_device* pnd);
  int (*initiator_init)(nfc_device* pnd);
  int (*set_property_bool)(nfc_device* pnd, const nfc_property property, const bool bEnable);
  int (*transceive_bytes)(nfc_device* pnd, const uint8_t* pbtTx, const size_t szTx, uint8_t* pbtRx, const size_t szRx, int timeout);
  int (*select_passive_target)(
      nfc_device* pnd,
      const nfc_modulation nm,
      const uint8_t* pbtInitData,
      const size_t szInitData,
      nfc_target* pnt);
} LibNfc;

static void set_result(TerminalCardResult* result, int status, const char* uid, const char* message) {
  result->status = status;
  snprintf(result->uid, TERMINAL_UID_SIZE, "%s", uid == NULL ? "" : uid);
  snprintf(result->message, TERMINAL_MESSAGE_SIZE, "%s", message);
}

static int hex_value(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}

static int parse_key_hex(const char* hex, uint8_t* key) {
  char clean[13] = {0};
  int clean_len = 0;
  for (const char* p = hex; p != NULL && *p != '\0'; p++) {
    if (*p == ' ' || *p == ':' || *p == '-') continue;
    if (clean_len >= 12) return 0;
    if (hex_value(*p) < 0) return 0;
    clean[clean_len++] = *p;
  }
  if (clean_len != 12) return 0;
  for (int i = 0; i < 6; i++) {
    int hi = hex_value(clean[i * 2]);
    int lo = hex_value(clean[i * 2 + 1]);
    key[i] = (uint8_t)((hi << 4) | lo);
  }
  return 1;
}

__declspec(dllexport) int terminal_configure_key_b(const char* key_b_hex, int sector) {
  uint8_t parsed[6];
  if (!parse_key_hex(key_b_hex, parsed)) {
    return 1;
  }
  memcpy(g_key_b, parsed, sizeof(g_key_b));
  g_sector = sector <= 0 ? 1 : sector;
  return 0;
}

static void uid_to_hex(const uint8_t* uid, size_t uid_len, char* output, size_t output_len) {
  size_t offset = 0;
  for (size_t i = 0; i < uid_len && offset + 2 < output_len; i++) {
    offset += snprintf(output + offset, output_len - offset, "%02X", uid[i]);
  }
}

static FARPROC load_symbol(TerminalCardResult* result, HMODULE library, const char* name) {
  FARPROC symbol = GetProcAddress(library, name);
  if (symbol == NULL) {
    char message[TERMINAL_MESSAGE_SIZE] = {0};
    snprintf(message, sizeof(message), "Символ libnfc не найден: %s", name);
    set_result(result, 1, "", message);
  }
  return symbol;
}

static int load_libnfc(TerminalCardResult* result, LibNfc* lib) {
  memset(lib, 0, sizeof(*lib));
  lib->handle = LoadLibraryA("libnfc.dll");
  if (lib->handle == NULL) {
    lib->handle = LoadLibraryA("C:\\libs\\libnfc\\build-local\\libnfc\\libnfc.dll");
  }
  if (lib->handle == NULL) {
    set_result(result, 1, "", "Файл libnfc.dll не найден");
    return 0;
  }

  lib->init = (void (*)(nfc_context**))load_symbol(result, lib->handle, "nfc_init");
  lib->exit = (void (*)(nfc_context*))load_symbol(result, lib->handle, "nfc_exit");
  lib->list_devices = (size_t(*)(nfc_context*, nfc_connstring[], size_t))load_symbol(result, lib->handle, "nfc_list_devices");
  lib->open = (nfc_device* (*)(nfc_context*, const nfc_connstring))load_symbol(result, lib->handle, "nfc_open");
  lib->close = (void (*)(nfc_device*))load_symbol(result, lib->handle, "nfc_close");
  lib->initiator_init = (int (*)(nfc_device*))load_symbol(result, lib->handle, "nfc_initiator_init");
  lib->set_property_bool =
      (int (*)(nfc_device*, const nfc_property, const bool))load_symbol(result, lib->handle, "nfc_device_set_property_bool");
  lib->transceive_bytes =
      (int (*)(nfc_device*, const uint8_t*, const size_t, uint8_t*, const size_t, int))load_symbol(
          result,
          lib->handle,
          "nfc_initiator_transceive_bytes");
  lib->select_passive_target =
      (int (*)(nfc_device*, const nfc_modulation, const uint8_t*, const size_t, nfc_target*))load_symbol(
          result,
          lib->handle,
          "nfc_initiator_select_passive_target");

  if (lib->init == NULL || lib->exit == NULL || lib->list_devices == NULL || lib->open == NULL || lib->close == NULL ||
      lib->initiator_init == NULL || lib->set_property_bool == NULL || lib->transceive_bytes == NULL ||
      lib->select_passive_target == NULL) {
    FreeLibrary(lib->handle);
    memset(lib, 0, sizeof(*lib));
    return 0;
  }
  return 1;
}

static int mifare_auth_a(LibNfc* lib, nfc_device* device, uint8_t block, const uint8_t* uid) {
  uint8_t command[12] = {0}; // буфер команды 12 байт (стандартная MIFARE Auth).
  uint8_t response[265] = {0};  // буфер ответа от ридера
  command[0] = 0x60; //Код команды MIFARE Authenticate A
  command[1] = block; //Номер блока для аутентификации с блока 4 сектора 1
  memcpy(command + 2, g_key_b, 6); //Ключ A из g_key_b (задан в terminal_configure_key_b из Flutter).
  memcpy(command + 8, uid, 4); //UID карты
  //[0x60][block][key 6 bytes][uid 4 bytes] - стандартная команда аутентификации MIFARE
  lib->set_property_bool(device, NP_EASY_FRAMING, true); 
  // NP_EASY_FRAMING hежим libnfc для коротких MIFARE-кадров
  return lib->transceive_bytes(device, command, sizeof(command), response, sizeof(response), 1000) >= 0;
  //1000 мс - таймаут для получения ответа от ридера
}

static int mifare_read_block(LibNfc* lib, nfc_device* device, uint8_t block, uint8_t* data) {
  //command[0] = 0x30  — READ
  //command[1] = block — какой блок (4, 5, 6…)
  uint8_t command[2] = {0x30, block};
  uint8_t response[265] = {0}; // буфер ответа от ридера  
  lib->set_property_bool(device, NP_EASY_FRAMING, true); // NP_EASY_FRAMING hежим libnfc для коротких MIFARE-кадров
  //отправка команды и получение ответа от ридера
  int received = lib->transceive_bytes(device, command, sizeof(command), response, sizeof(response), 1000); // 1000 мс - таймаут для получения ответа от ридера
  if (received != 16 && received != 18) { // 16 байт - данные блока, 18 байт - данные блока с контрольной суммой
    return 0;
  }
  memcpy(data, response, 16); // копируем данные из ответа в data
  return 1;
}

static int mifare_write_block(LibNfc* lib, nfc_device* device, uint8_t block, const uint8_t* data) {
  uint8_t command[18] = {0};
  uint8_t response[265] = {0};
  command[0] = 0xA0;
  command[1] = block;
  memcpy(command + 2, data, 16);
  lib->set_property_bool(device, NP_EASY_FRAMING, true);
  return lib->transceive_bytes(device, command, sizeof(command), response, sizeof(response), 1000) >= 0;
}

static int32_t read_i32_le(const uint8_t* data) {
  return (int32_t)((uint32_t)data[0] | ((uint32_t)data[1] << 8) | ((uint32_t)data[2] << 16) | ((uint32_t)data[3] << 24));
}

static void write_i32_le(uint8_t* data, int32_t value) {
  data[0] = (uint8_t)(value & 0xff);
  data[1] = (uint8_t)((value >> 8) & 0xff);
  data[2] = (uint8_t)((value >> 16) & 0xff);
  data[3] = (uint8_t)((value >> 24) & 0xff);
}

static uint8_t block_checksum(const uint8_t* data) {
  uint8_t checksum = 0;
  for (int i = 0; i < 15; i++) {
    checksum ^= data[i];
  }
  return checksum;
}

static void bytes_to_printable(const uint8_t* data, size_t data_len, char* output, size_t output_len) {
  size_t len = 0;
  while (len < data_len && data[len] != 0) {
    len++;
  }
  if (len >= output_len) {
    len = output_len - 1;
  }
  memcpy(output, data, len);
  output[len] = '\0';
}

static void copy_text_to_block(uint8_t* block, const char* text) {
  memset(block, 0, 16);
  if (text == NULL) return;
  size_t len = strlen(text);
  if (len > 15) len = 15;
  memcpy(block, text, len);
}

static void append_block_hex(char* output, size_t output_len, int block, const uint8_t* data) {
  size_t offset = strlen(output);
  if (offset >= output_len) return;
  offset += snprintf(output + offset, output_len - offset, "B%d:", block);
  for (int i = 0; i < 16 && offset + 4 < output_len; i++) {
    offset += snprintf(output + offset, output_len - offset, " %02X", data[i]);
  }
  if (offset + 2 < output_len) {
    snprintf(output + offset, output_len - offset, "\n");
  }
}

static void parse_transport_blocks(TerminalCardResult* result, const uint8_t block4[16], const uint8_t block5[16], const uint8_t block6[16]) {
  result->sector = g_sector;
  if (memcmp(block4, TRANSPORT_CARD_MAGIC, TRANSPORT_CARD_MAGIC_SIZE) != 0) {
    result->initialized = 0;
    result->checksum_valid = 0;
    snprintf(result->message, TERMINAL_MESSAGE_SIZE, "Сектор данных карты не инициализирован");
    return;
  }

  result->initialized = 1;
  result->blocked = block4[7] != 0;
  result->balance = read_i32_le(block4 + 8);
  result->tariff_type = block4[12];
  result->transaction_counter = (int)block4[13] | ((int)block4[14] << 8);
  result->checksum_valid = block_checksum(block4) == block4[15];
  bytes_to_printable(block5, 16, result->owner_name, TERMINAL_OWNER_SIZE);
  bytes_to_printable(block6, 16, result->card_number, TERMINAL_CARD_NUMBER_SIZE);
}

static void build_transport_blocks(
    const char* card_number,
    const char* owner_name,
    int balance,
    int blocked,
    int tariff_type,
    uint8_t block4[16],
    uint8_t block5[16],
    uint8_t block6[16]) {
  memset(block4, 0, 16);
  memcpy(block4, TRANSPORT_CARD_MAGIC, TRANSPORT_CARD_MAGIC_SIZE);
  block4[6] = 1;
  block4[7] = blocked ? 1 : 0;
  write_i32_le(block4 + 8, balance);
  block4[12] = (uint8_t)tariff_type;
  block4[13] = 0;
  block4[14] = 0;
  block4[15] = block_checksum(block4);
  copy_text_to_block(block5, owner_name);
  copy_text_to_block(block6, card_number);
}

//экспорт функции terminal_read_card
__declspec(dllexport) TerminalCardResult terminal_read_card(void) {
  TerminalCardResult result; // структура для результата
  memset(&result, 0, sizeof(result)); // обнуляем структуру

  //загрузка libnfc
  LibNfc lib;
  if (!load_libnfc(&result, &lib)) {
    return result;
  }

  nfc_context* context = NULL; //контекст libnfc
  lib.init(&context); //инициализация libnfc
  if (context == NULL) { //если контекст не инициализирован
    FreeLibrary(lib.handle); //освобождаем библиотеку
    set_result(&result, 1, "", "Не удалось инициализировать libnfc"); //устанавливаем результат ошибки
    return result;
  }

  /* --- Открытие PN532: LIBNFC_DEVICE или первое устройство из списка --- */
  const char* configured_device = getenv("LIBNFC_DEVICE"); //получаем устройство из переменной окружения
  nfc_connstring devices[8]; //массив устройств
  nfc_device* device = NULL;
  if (configured_device != NULL && configured_device[0] != '\0') {
    device = lib.open(context, configured_device); // открываем устройство из переменной окружения
  } else {
    const size_t device_count = lib.list_devices(context, devices, 8); // получаем количество устройств
    if (device_count > 0) {
      device = lib.open(context, devices[0]); // открываем первое устройство
    }
  }
  if (device == NULL) {
    lib.exit(context); // выходим из контекста
    FreeLibrary(lib.handle); // освобо ждаем библиотеку
    set_result(&result, 1, "", "Не удалось открыть PN532 reader, установи LIBNFC_DEVICE"); // устанавливаем результат ошибки
    return result;
  }

  /* Режим инициатора: ридер опрашивает карту в поле. */
  if (lib.initiator_init(device) < 0) { // pn532 в режиме инициатора
    lib.close(device); // закрываем устройство
    lib.exit(context); // выходим из контекста
    FreeLibrary(lib.handle); // освобож даем библиотеку
    set_result(&result, 1, "", "Не удалось инициализировать NFC initiator"); // устанавливаем результат ошибки
    return result;
  }
  lib.set_property_bool(device, NP_INFINITE_SELECT, false); // устанавливаем свойство бесконечного выбора
  //не висеть в бесконечном цикле на одном select

  // ISO14443A: найти карту (иначе Dart waitForCard повторит попытку)
  nfc_modulation modulation; 
  modulation.nmt = NMT_ISO14443A; // ISO14443A
  modulation.nbr = NBR_106; // 106 kbps
  nfc_target target; 
  const int selected = lib.select_passive_target(device, modulation, NULL, 0, &target); 
  //есть ли карта в поле
  if (selected <= 0) {
    lib.close(device); // закрываем устройство
    lib.exit(context); // выходим из контекста
    FreeLibrary(lib.handle); // освобождаем библиотеку
    set_result(&result, 1, "", "Карта ISO14443A не найдена"); // устанавливаем результат ошибки
    return result;
  }

  char uid[TERMINAL_UID_SIZE] = {0}; // uid карты
  uid_to_hex(target.nti.nai.abtUid, target.nti.nai.szUidLen, uid, sizeof(uid));
  snprintf(result.uid, TERMINAL_UID_SIZE, "%s", uid); // устанавливаем uid в результат для flutter

  /* Сектор 1 -> блоки 4,5,6 (7 — trailer с ключами, не читаем здесь). */
  const uint8_t first_block = (uint8_t)(g_sector * 4);
  if (target.nti.nai.szUidLen < 4) { //Для MIFARE auth libnfc нужно минимум 4 байта UID
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "UID карты слишком короткий для аутентификации MIFARE");
    return result;
  }

  /* Key A из g_key_b (задан в terminal_configure_key_b из Flutter). */
  if (!mifare_auth_a(&lib, device, first_block, target.nti.nai.abtUid)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Ошибка аутентификации MIFARE по Key A");
    return result;
  }

  /* B4: баланс, blocked, счётчик; B5: имя; B6: номер карты. */
  uint8_t block4[16] = {0};
  uint8_t block5[16] = {0};
  uint8_t block6[16] = {0};
  if (!mifare_read_block(&lib, device, first_block, block4) ||
      !mifare_read_block(&lib, device, first_block + 1, block5) ||
      !mifare_read_block(&lib, device, first_block + 2, block6)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Не удалось прочитать блоки данных транспортной карты");
    return result;
  }
  //добавляем блоки в результат для ui чтобы отобразить как B4: 54 43 41 52 44 31
  append_block_hex(result.raw_blocks, TERMINAL_RAW_BLOCKS_SIZE, first_block, block4);
  append_block_hex(result.raw_blocks, TERMINAL_RAW_BLOCKS_SIZE, first_block + 1, block5);
  append_block_hex(result.raw_blocks, TERMINAL_RAW_BLOCKS_SIZE, first_block + 2, block6);
  parse_transport_blocks(&result, block4, block5, block6); //парсим блоки в результат для flutter
  // в parse_transport_blocks отправляем ссылку на result
  if (result.card_number[0] == '\0') {
    snprintf(result.card_number, TERMINAL_CARD_NUMBER_SIZE, "%s", uid);
  } //если номер карты не установлен, устанавливаем uid в номер карты
  char message[TERMINAL_MESSAGE_SIZE] = {0};
  snprintf( //устанавливаем сообщение в результат для flutter
      message,
      sizeof(message),
      "%s; ATQA %02X%02X, SAK %02X",
      result.message[0] == '\0' ? "Данные карты прочитаны" : result.message,
      target.nti.nai.abtAtqa[0],
      target.nti.nai.abtAtqa[1],
      target.nti.nai.btSak);

  lib.close(device);
  lib.exit(context);
  FreeLibrary(lib.handle);

  set_result(&result, 0, uid, message); /* status 0 -> успех для Dart _convert */
  return result;
}

__declspec(dllexport) TerminalCardResult terminal_read_uid(void) {
  TerminalCardResult result;
  memset(&result, 0, sizeof(result));

  LibNfc lib;
  if (!load_libnfc(&result, &lib)) {
    return result;
  }

  nfc_context* context = NULL;
  lib.init(&context);
  if (context == NULL) {
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось инициализировать libnfc");
    return result;
  }

  const char* configured_device = getenv("LIBNFC_DEVICE");
  nfc_connstring devices[8];
  nfc_device* device = NULL;
  if (configured_device != NULL && configured_device[0] != '\0') {
    device = lib.open(context, configured_device);
  } else {
    const size_t device_count = lib.list_devices(context, devices, 8);
    if (device_count > 0) {
      device = lib.open(context, devices[0]);
    }
  }
  if (device == NULL) {
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось открыть PN532 reader, установи LIBNFC_DEVICE");
    return result;
  }

  if (lib.initiator_init(device) < 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось инициализировать NFC initiator");
    return result;
  }
  lib.set_property_bool(device, NP_INFINITE_SELECT, false);

  nfc_modulation modulation;
  modulation.nmt = NMT_ISO14443A;
  modulation.nbr = NBR_106;
  nfc_target target;
  const int selected = lib.select_passive_target(device, modulation, NULL, 0, &target);
  if (selected <= 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Карта ISO14443A не найдена");
    return result;
  }

  char uid[TERMINAL_UID_SIZE] = {0};
  uid_to_hex(target.nti.nai.abtUid, target.nti.nai.szUidLen, uid, sizeof(uid));
  char message[TERMINAL_MESSAGE_SIZE] = {0};
  snprintf(
      message,
      sizeof(message),
      "UID прочитан; ATQA %02X%02X, SAK %02X",
      target.nti.nai.abtAtqa[0],
      target.nti.nai.abtAtqa[1],
      target.nti.nai.btSak);

  lib.close(device);
  lib.exit(context);
  FreeLibrary(lib.handle);

  set_result(&result, 0, uid, message);
  snprintf(result.card_number, TERMINAL_CARD_NUMBER_SIZE, "%s", uid);
  return result;
}

__declspec(dllexport) TerminalCardResult terminal_write_card_balance(int balance) {
  TerminalCardResult result;
  memset(&result, 0, sizeof(result));
  if (balance < 0) {
    set_result(&result, 1, "", "Баланс не может быть отрицательным");
    return result;
  }

  LibNfc lib;
  if (!load_libnfc(&result, &lib)) {
    return result;
  }

  nfc_context* context = NULL;
  lib.init(&context);
  if (context == NULL) {
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось инициализировать libnfc");
    return result;
  }

  const char* configured_device = getenv("LIBNFC_DEVICE");
  nfc_connstring devices[8];
  nfc_device* device = NULL;
  if (configured_device != NULL && configured_device[0] != '\0') {
    device = lib.open(context, configured_device);
  } else {
    const size_t device_count = lib.list_devices(context, devices, 8);
    if (device_count > 0) {
      device = lib.open(context, devices[0]);
    }
  }
  if (device == NULL) {
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось открыть PN532 reader, установи LIBNFC_DEVICE");
    return result;
  }
  if (lib.initiator_init(device) < 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось инициализировать NFC initiator");
    return result;
  }
  lib.set_property_bool(device, NP_INFINITE_SELECT, false);

  nfc_modulation modulation;
  modulation.nmt = NMT_ISO14443A;
  modulation.nbr = NBR_106;
  nfc_target target;
  const int selected = lib.select_passive_target(device, modulation, NULL, 0, &target);
  if (selected <= 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Карта ISO14443A не найдена");
    return result;
  }

  char uid[TERMINAL_UID_SIZE] = {0};
  uid_to_hex(target.nti.nai.abtUid, target.nti.nai.szUidLen, uid, sizeof(uid));
  if (target.nti.nai.szUidLen < 4) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "UID карты слишком короткий для аутентификации MIFARE");
    return result;
  }

  const uint8_t first_block = (uint8_t)(g_sector * 4);
  if (!mifare_auth_a(&lib, device, first_block, target.nti.nai.abtUid)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Ошибка аутентификации MIFARE по Key A");
    return result;
  }

  uint8_t block4[16] = {0};
  if (!mifare_read_block(&lib, device, first_block, block4)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Не удалось прочитать блок баланса перед записью");
    return result;
  }
  if (memcmp(block4, TRANSPORT_CARD_MAGIC, TRANSPORT_CARD_MAGIC_SIZE) != 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Сектор данных карты не инициализирован");
    return result;
  }

  write_i32_le(block4 + 8, balance);
  uint16_t counter = (uint16_t)block4[13] | ((uint16_t)block4[14] << 8);
  counter++;
  block4[13] = (uint8_t)(counter & 0xff);
  block4[14] = (uint8_t)((counter >> 8) & 0xff);
  block4[15] = block_checksum(block4);
  if (!mifare_write_block(&lib, device, first_block, block4)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Не удалось записать блок баланса карты");
    return result;
  }

  lib.close(device);
  lib.exit(context);
  FreeLibrary(lib.handle);
  return terminal_read_card();
}

__declspec(dllexport) TerminalCardResult terminal_initialize_card(
    const char* card_number,
    const char* owner_name,
    int balance,
    int blocked,
    int tariff_type) {
  TerminalCardResult result;
  memset(&result, 0, sizeof(result));
  if (card_number == NULL || card_number[0] == '\0') {
    set_result(&result, 1, "", "Номер карты обязателен");
    return result;
  }
  if (balance < 0) {
    set_result(&result, 1, "", "Баланс не может быть отрицательным");
    return result;
  }

  LibNfc lib;
  if (!load_libnfc(&result, &lib)) {
    return result;
  }

  nfc_context* context = NULL;
  lib.init(&context);
  if (context == NULL) {
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось инициализировать libnfc");
    return result;
  }

  const char* configured_device = getenv("LIBNFC_DEVICE");
  nfc_connstring devices[8];
  nfc_device* device = NULL;
  if (configured_device != NULL && configured_device[0] != '\0') {
    device = lib.open(context, configured_device);
  } else {
    const size_t device_count = lib.list_devices(context, devices, 8);
    if (device_count > 0) {
      device = lib.open(context, devices[0]);
    }
  }
  if (device == NULL) {
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось открыть PN532 reader, установи LIBNFC_DEVICE");
    return result;
  }
  if (lib.initiator_init(device) < 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Не удалось инициализировать NFC initiator");
    return result;
  }
  lib.set_property_bool(device, NP_INFINITE_SELECT, false);

  nfc_modulation modulation;
  modulation.nmt = NMT_ISO14443A;
  modulation.nbr = NBR_106;
  nfc_target target;
  const int selected = lib.select_passive_target(device, modulation, NULL, 0, &target);
  if (selected <= 0) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, "", "Карта ISO14443A не найдена");
    return result;
  }

  char uid[TERMINAL_UID_SIZE] = {0};
  uid_to_hex(target.nti.nai.abtUid, target.nti.nai.szUidLen, uid, sizeof(uid));
  if (target.nti.nai.szUidLen < 4) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "UID карты слишком короткий для аутентификации MIFARE");
    return result;
  }

  const uint8_t first_block = (uint8_t)(g_sector * 4);
  if (!mifare_auth_a(&lib, device, first_block, target.nti.nai.abtUid)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Ошибка аутентификации MIFARE по Key A");
    return result;
  }

  uint8_t block4[16] = {0};
  uint8_t block5[16] = {0};
  uint8_t block6[16] = {0};
  build_transport_blocks(card_number, owner_name, balance, blocked, tariff_type, block4, block5, block6);

  if (!mifare_write_block(&lib, device, first_block, block4) ||
      !mifare_write_block(&lib, device, first_block + 1, block5) ||
      !mifare_write_block(&lib, device, first_block + 2, block6)) {
    lib.close(device);
    lib.exit(context);
    FreeLibrary(lib.handle);
    set_result(&result, 1, uid, "Не удалось инициализировать блоки данных карты");
    return result;
  }

  lib.close(device);
  lib.exit(context);
  FreeLibrary(lib.handle);
  return terminal_read_card();
}
