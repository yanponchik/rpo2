import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;
import 'package:http/io_client.dart';

import '../models/terminal_card.dart';

class BackendApi {
  const BackendApi({required this.baseUrl, required this.token});

  final String baseUrl;
  final String token;

  Map<String, String> get _headers => {
    'Accept': 'application/json',
    'Content-Type': 'application/json',
    if (token.trim().isNotEmpty)
      'Authorization': token.trim().startsWith('Bearer ')
          ? token.trim()
          : 'Bearer ${token.trim()}',
  };

  Future<void> authorizeDebit({
    required String cardNumber,
    required int amount,
  }) async {
    final response = await _post('/terminal-api/authorize', {
      'card_number': cardNumber,
      'amount': amount,
    });
    if (response['authorized'] != true) {
      throw BackendException(
        (response['message'] ?? 'Операция отклонена').toString(),
      );
    }
  }

  Future<void> completeOperation({
    required String cardNumber,
    required int amount,
    required int balanceAfter,
    required int terminalId,
  }) async {
    await _post('/terminal-api/complete', {
      'card_number': cardNumber,
      'amount': amount,
      'balance_after': balanceAfter,
      'terminal_id': terminalId,
    });
  }

  Future<String> loadKeyA({int sector = 1}) async {
    final keys = await _get('/terminal-api/keys');
    if (keys is! List) {
      throw const BackendException('Backend вернул некорректный список ключей');
    }
    for (final key in keys) {
      if (key is! Map<String, dynamic>) continue;
      final keyType = (key['key_type'] ?? 'A').toString().toUpperCase();
      final keySector = _asInt(key['sector'], fallback: 1);
      final value = (key['key_value'] ?? '').toString().trim();
      if (keyType == 'A' && keySector == sector && value.isNotEmpty) {
        return value;
      }
    }
    throw BackendException('Key A для сектора $sector не найден в backend');
  }

  Future<TerminalCard> loadCardByNumber(String cardNumber) async {
    final cards = await _get('/cards');
    if (cards is! List) {
      throw const BackendException('Backend вернул некорректный список карт');
    }
    final requested = normalizeUid(cardNumber);
    for (final card in cards) {
      if (card is! Map<String, dynamic>) continue;
      final parsed = TerminalCard.fromJson(card);
      if (parsed.cardNumber == requested || parsed.uid == requested) {
        return parsed;
      }
    }
    throw BackendException('Карта $cardNumber не найдена в backend');
  }

  Future<Object?> _get(String path) async {
    final uri = Uri.parse('${baseUrl.replaceAll(RegExp(r'/$'), '')}$path');
    final client = _clientFor(uri);
    late final http.Response response;
    try {
      response = await client.get(uri, headers: _headers);
    } finally {
      client.close();
    }
    return _decodeResponse(response);
  }

  Future<Map<String, dynamic>> _post(
    String path,
    Map<String, Object> body,
  ) async {
    final uri = Uri.parse('${baseUrl.replaceAll(RegExp(r'/$'), '')}$path');
    final client = _clientFor(uri);
    late final http.Response response;
    try {
      response = await client.post(
        uri,
        headers: _headers,
        body: jsonEncode(body),
      );
    } finally {
      client.close();
    }

    final decoded = _decodeResponse(response);
    final data = decoded is Map<String, dynamic>
        ? decoded
        : <String, dynamic>{};
    return data;
  }

  Object? _decodeResponse(http.Response response) {
    final text = response.body;
    final Object? decoded = text.isEmpty ? null : jsonDecode(text);
    final data = decoded is Map<String, dynamic>
        ? decoded
        : <String, dynamic>{};

    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw BackendException(
        (data['error'] ?? response.reasonPhrase ?? 'Ошибка backend').toString(),
      );
    }
    return decoded;
  }

  http.Client _clientFor(Uri uri) {
    if (uri.scheme == 'https' &&
        (uri.host == 'localhost' || uri.host == '127.0.0.1')) {
      final client = HttpClient()
        ..badCertificateCallback = (certificate, host, port) =>
            host == 'localhost' || host == '127.0.0.1';
      return IOClient(client);
    }
    return http.Client();
  }
}

int _asInt(Object? value, {required int fallback}) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  if (value is String) return int.tryParse(value.trim()) ?? fallback;
  return fallback;
}

class BackendException implements Exception {
  const BackendException(this.message);

  final String message;

  @override
  String toString() => message;
}
