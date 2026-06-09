import 'dart:ffi';
import 'dart:io';
import 'dart:convert';

import 'package:ffi/ffi.dart';

import '../models/native_card_result.dart';

final class _NativeResult extends Struct {
  @Int32()
  external int status;

  @Int32()
  external int balance;

  @Int32()
  external int blocked;

  @Int32()
  external int initialized;

  @Int32()
  external int checksumValid;

  @Int32()
  external int sector;

  @Int32()
  external int tariffType;

  @Int32()
  external int transactionCounter;

  @Array(32)
  external Array<Uint8> uid;

  @Array(32)
  external Array<Uint8> cardNumber;

  @Array(64)
  external Array<Uint8> ownerName;

  @Array(256)
  external Array<Uint8> rawBlocks;

  @Array(256)
  external Array<Uint8> message;
}

typedef _ReadCardNative = _NativeResult Function();
typedef _ReadCardDart = _NativeResult Function();

typedef _ReadUidNative = _NativeResult Function();
typedef _ReadUidDart = _NativeResult Function();

typedef _ConfigureKeyANative = Int32 Function(Pointer<Utf8> key, Int32 sector);
typedef _ConfigureKeyADart = int Function(Pointer<Utf8> key, int sector);

typedef _WriteBalanceNative = _NativeResult Function(Int32 balance);
typedef _WriteBalanceDart = _NativeResult Function(int balance);

typedef _InitializeCardNative =
    _NativeResult Function(
      Pointer<Utf8> cardNumber,
      Pointer<Utf8> ownerName,
      Int32 balance,
      Int32 blocked,
      Int32 tariffType,
    );
typedef _InitializeCardDart =
    _NativeResult Function(
      Pointer<Utf8> cardNumber,
      Pointer<Utf8> ownerName,
      int balance,
      int blocked,
      int tariffType,
    );

class NativeCardService {
  NativeCardService() {
    if (!Platform.isWindows) {
      _loadError = 'Native NFC поддержан только в Windows-сборке терминала';
      return;
    }

    try {
      final library = DynamicLibrary.open('terminal_native.dll');
      _readCard = library.lookupFunction<_ReadCardNative, _ReadCardDart>(
        'terminal_read_card',
      );
      _readUid = library.lookupFunction<_ReadUidNative, _ReadUidDart>(
        'terminal_read_uid',
      );
      _configureKeyA = library
          .lookupFunction<_ConfigureKeyANative, _ConfigureKeyADart>(
            'terminal_configure_key_b',
          );
      _writeBalance = library
          .lookupFunction<_WriteBalanceNative, _WriteBalanceDart>(
            'terminal_write_card_balance',
          );
      _initializeCard = library
          .lookupFunction<_InitializeCardNative, _InitializeCardDart>(
            'terminal_initialize_card',
          );
    } on Object catch (error) {
      _loadError = 'Не найден terminal_native.dll: $error';
    }
  }

  _ReadCardDart? _readCard;
  _ReadUidDart? _readUid;
  _ConfigureKeyADart? _configureKeyA;
  _WriteBalanceDart? _writeBalance;
  _InitializeCardDart? _initializeCard;
  String? _loadError;

  /// Передаёт Key A и номер сектора в native (terminal_configure_key_b).
  /// Ключ хранится в C до следующего чтения/записи карты.
  void configureKeyA(String key, {int sector = 1}) {
    // Указатель на C-функцию из terminal_native.dll 
    final configure = _configureKeyA;
    if (configure == null) {
      throw NativeCardException(_loadError ?? 'Native DLL не загружена');
    }
    // FFI принимает C-строку (UTF-8 + нулевой байт), не Dart String.
    final nativeKey = key.toNativeUtf8();
    try {
      // 0 = ключ принят, 1 = невалидный hex (12 символов).
      final result = configure(nativeKey, sector);
      if (result != 0) {
        throw const NativeCardException('Некорректный Key A');
      }
    } finally {
      // Память под toNativeUtf8() нужно освобождать вручную.
      calloc.free(nativeKey);
    }
  }

  Future<NativeCardResult> readCard() async {
    final read = _readCard;
    if (read == null) {
      throw NativeCardException(_loadError ?? 'Native DLL не загружена');
    }
    return _convert(read());
  }

  Future<NativeCardResult> readUid() async {
    final read = _readUid;
    if (read == null) {
      throw NativeCardException(_loadError ?? 'Native DLL не загружена');
    }
    return _convert(read());
  }

  Future<NativeCardResult> writeCardBalance(int balance) async {
    final write = _writeBalance;
    if (write == null) {
      throw NativeCardException(_loadError ?? 'Native DLL не загружена');
    }
    return _convert(write(balance));
  }

  Future<NativeCardResult> initializeCard({
    required String cardNumber,
    required String ownerName,
    required int balance,
    required bool blocked,
    int tariffType = 0,
  }) async {
    final initialize = _initializeCard;
    if (initialize == null) {
      throw NativeCardException(_loadError ?? 'Native DLL не загружена');
    }
    final nativeCardNumber = cardNumber.toNativeUtf8();
    final nativeOwnerName = ownerName.toNativeUtf8();
    try {
      return _convert(
        initialize(
          nativeCardNumber,
          nativeOwnerName,
          balance,
          blocked ? 1 : 0,
          tariffType,
        ),
      );
    } finally {
      calloc.free(nativeCardNumber);
      calloc.free(nativeOwnerName);
    }
  }

  Future<NativeCardResult> waitForInitializeCard({
    required String cardNumber,
    required String ownerName,
    required int balance,
    required bool blocked,
    int tariffType = 0,
    Duration pollInterval = const Duration(milliseconds: 700),
    Duration timeout = const Duration(seconds: 20),
    void Function(int attempt)? onWaiting,
    bool Function()? shouldCancel,
  }) async {
    final deadline = DateTime.now().add(timeout);
    var attempt = 0;
    while (true) {
      if (shouldCancel?.call() ?? false) {
        throw const NativeCardException('Ожидание карты отменено');
      }
      if (DateTime.now().isAfter(deadline)) {
        throw const NativeCardException('Карта не приложена в течение 20 секунд');
      }
      attempt++;
      onWaiting?.call(attempt);

      try {
        return await initializeCard(
          cardNumber: cardNumber,
          ownerName: ownerName,
          balance: balance,
          blocked: blocked,
          tariffType: tariffType,
        );
      } on NativeCardException catch (error) {
        if (!_isCardMissing(error.message)) rethrow;
        await Future<void>.delayed(pollInterval);
      }
    }
  }

  Future<NativeCardResult> waitForWriteBalance(
    int balance, {
    Duration pollInterval = const Duration(milliseconds: 700),
    Duration timeout = const Duration(seconds: 20),
    void Function(int attempt)? onWaiting,
    bool Function()? shouldCancel,
  }) async {
    final deadline = DateTime.now().add(timeout);
    var attempt = 0;
    while (true) {
      if (shouldCancel?.call() ?? false) {
        throw const NativeCardException('Ожидание карты отменено');
      }
      if (DateTime.now().isAfter(deadline)) {
        throw const NativeCardException('Карта не приложена в течение 20 секунд');
      }
      attempt++;
      onWaiting?.call(attempt);

      try {
        return await writeCardBalance(balance);
      } on NativeCardException catch (error) {
        if (!_isCardMissing(error.message)) rethrow;
        await Future<void>.delayed(pollInterval);
      }
    }
  }

  Future<NativeCardResult> waitForCard({
    Duration pollInterval = const Duration(milliseconds: 700),
    Duration timeout = const Duration(seconds: 20),
    void Function(int attempt)? onWaiting,
    bool Function()? shouldCancel,
  }) async {
    final deadline = DateTime.now().add(timeout);
    var attempt = 0;
    while (true) {
      if (shouldCancel?.call() ?? false) {
        throw const NativeCardException('Ожидание карты отменено');
      }
      if (DateTime.now().isAfter(deadline)) {
        throw const NativeCardException('Карта не приложена в течение 20 секунд');
      }
      attempt++;
      onWaiting?.call(attempt);

      try {
        return await readCard();
      } on NativeCardException catch (error) {
        if (!_isCardMissing(error.message)) rethrow;
        await Future<void>.delayed(pollInterval);
      }
    }
  }

  Future<NativeCardResult> waitForUid({
    Duration pollInterval = const Duration(milliseconds: 700),
    Duration timeout = const Duration(seconds: 20),
    void Function(int attempt)? onWaiting,
    bool Function()? shouldCancel,
  }) async {
    final deadline = DateTime.now().add(timeout);
    var attempt = 0;
    while (true) {
      if (shouldCancel?.call() ?? false) {
        throw const NativeCardException('Ожидание карты отменено');
      }
      if (DateTime.now().isAfter(deadline)) {
        throw const NativeCardException('Карта не приложена в течение 20 секунд');
      }
      attempt++;
      onWaiting?.call(attempt);

      try {
        return await readUid();
      } on NativeCardException catch (error) {
        if (!_isCardMissing(error.message)) rethrow;
        await Future<void>.delayed(pollInterval);
      }
    }
  }

  /// Карты нет в поле — повторяем опрос. Ошибки ридера/ключа не считаем «нет карты».
  bool _isCardMissing(String message) {
    final lower = message.toLowerCase();
    return lower.contains('iso14443a не найдена') ||
        lower.contains('card was not found') ||
        lower.contains('target was not found') ||
        lower.contains('no tag') ||
        lower.contains('timeout');
  }

  NativeCardResult _convert(_NativeResult native) {
    final message = _readCString(native.message);
    if (native.status != 0) {
      throw NativeCardException(
        message.isEmpty ? 'Ошибка PN532/libnfc' : message,
      );
    }
    return NativeCardResult(
      uid: _readCString(native.uid, 32),
      cardNumber: _readCString(native.cardNumber, 32),
      ownerName: _readCString(native.ownerName, 64),
      balance: native.balance,
      blocked: native.blocked != 0,
      initialized: native.initialized != 0,
      checksumValid: native.checksumValid != 0,
      sector: native.sector,
      tariffType: native.tariffType,
      transactionCounter: native.transactionCounter,
      rawBlocks: _readCString(native.rawBlocks, 256),
      message: message,
    );
  }

  String _readCString(Array<Uint8> bytes, [int maxLength = 256]) {
    final units = <int>[];
    for (var i = 0; i < maxLength; i++) {
      final value = bytes[i];
      if (value == 0) break;
      units.add(value);
    }
    return utf8.decode(units, allowMalformed: true);
  }
}

class NativeCardException implements Exception {
  const NativeCardException(this.message);

  final String message;

  @override
  String toString() => message;
}
