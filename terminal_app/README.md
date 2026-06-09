# Transport Card Terminal

Flutter Windows-приложение терминала для PN532/libnfc.

## Как работает

1. Оператор выбирает действие: посмотреть баланс, списать деньги или пополнить деньги.
2. Flutter просит приложить карту к PN532.
3. Dart вызывает `terminal_native.dll` через FFI.
4. Native-код через `libnfc.dll` читает UID и данные карты из MIFARE Classic.
5. Для списания Flutter сначала запрашивает разрешение у backend (`/terminal-api/authorize`).
6. После одобрения баланс сначала изменяется на карте, затем отправляется подтверждение в backend (`/terminal-api/complete`).
7. Просмотр баланса/данных карты читается только с физической карты.

Баланс хранится на физической карте. Backend используется для авторизации и фиксации операций.

## Запуск

```powershell
C:\flutter\bin\flutter.bat run -d windows
```

Для сборки:

```powershell
C:\flutter\bin\flutter.bat build windows
```
