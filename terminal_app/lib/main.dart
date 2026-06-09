import 'package:flutter/material.dart';

import 'models/native_card_result.dart';
import 'models/terminal_card.dart';
import 'services/backend_api.dart';
import 'services/native_card_service.dart';

void main() {
  runApp(const TerminalApp());
}

class TerminalApp extends StatelessWidget {
  const TerminalApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      debugShowCheckedModeBanner: false,
      title: 'Transport Card Terminal',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.indigo),
        useMaterial3: true,
      ),
      home: const TerminalScreen(),
    );
  }
}

class TerminalScreen extends StatefulWidget {
  const TerminalScreen({super.key});

  @override
  State<TerminalScreen> createState() => _TerminalScreenState();
}

class _TerminalScreenState extends State<TerminalScreen> {
  static const int _maxCardBalance = 2147483647;

  final _apiBaseController = TextEditingController(
    text: 'https://localhost:8888/api/v1',
  );
  final _tokenController = TextEditingController();
  final _terminalIdController = TextEditingController(text: '1');
  final _amountController = TextEditingController();
  final _native = NativeCardService();

  NativeCardResult? _lastCard;
  bool _busy = false;
  bool _cancelRequested = false;
  String _status = 'Готово к работе с физической картой';
  final List<String> _events = [];
  String _activeKeyA = 'FFFFFFFFFFFF';
  bool _keyALoadedFromBackend = false;

  @override
  void dispose() {
    _apiBaseController.dispose();
    _tokenController.dispose();
    _terminalIdController.dispose();
    _amountController.dispose();
    super.dispose();
  }

  BackendApi get _backend => BackendApi(
    baseUrl: _apiBaseController.text.trim(),
    token: _tokenController.text.trim(),
  );

  Future<void> _readBalance() async {
    await _run('Приложите карту к PN532', () async {
      final card = await _waitForNativeCard();
      _ensureNativeCardReady(card);
      _addEvent('UID ${card.uid}: баланс на карте ${card.balance}');
    });
  }

  Future<void> _showCardInfo() async {
    await _run('Информация: приложите карту к PN532', () async {
      final card = await _waitForNativeCard();
      _addEvent(
        'Карта ${_cardNumber(card)}: владелец "${card.ownerName}", '
        'баланс ${card.balance}, blocked=${card.blocked}, sector=${card.sector}',
      );
    });
  }

  Future<void> _initializeCardFromBackend() async {
    await _run('Считайте карту для поиска в backend', () async {
      final uidCard = await _waitForCardUid();
      final backendCard = await _backend.loadCardByNumber(uidCard.uid);
      final initialized = await _waitForInitializeCard(backendCard);
      _addEvent(
        'UID ${uidCard.uid} найден в backend и записан на карту: '
        '${initialized.cardNumber}, владелец "${initialized.ownerName}", баланс ${initialized.balance}',
      );
    });
  }

  Future<void> _debit() async {
    final amount = _amount();
    if (amount == null) return;

    await _run('Списание: загрузка ключа с backend...', () async {
      await _ensureKeyAFromBackend();
      if (!mounted) return;
      setState(() {
        _status =
            'Списание: приложите карту к PN532 и не убирайте до конца операции';
      });

      final card = await _waitForNativeCard();
      _ensureNativeCardReady(card);
      if (card.balance < amount) {
        throw StateError('Недостаточно денег на карте');
      }

      await _backend.authorizeDebit(
        cardNumber: _cardNumber(card),
        amount: amount,
      );
      if (mounted) {
        setState(() {
          _status =
              'Транзакция одобрена backend, запись баланса: держите карту у PN532';
        });
      }
      _addEvent(
        'Транзакция одобрена: карта ${_cardNumber(card)}, сумма $amount',
      );

      final balanceAfter = card.balance - amount;
      _ensureBalanceFitsCard(balanceAfter);
      await _waitToWriteCardBalance(balanceAfter);
      await _backend.completeOperation(
        cardNumber: _cardNumber(card),
        amount: -amount,
        balanceAfter: balanceAfter,
        terminalId: _terminalId(),
      );

      _addEvent(
        'Списано $amount с карты ${_cardNumber(card)}. Новый баланс на карте: $balanceAfter',
      );
    });
  }

  Future<void> _topUp() async {
    final amount = _amount();
    if (amount == null) return;

    await _run('Пополнение: загрузка ключа с backend...', () async {
      await _ensureKeyAFromBackend();
      if (!mounted) return;
      setState(() {
        _status =
            'Пополнение: приложите карту к PN532 и не убирайте до конца операции';
      });

      final card = await _waitForNativeCard();
      _ensureNativeCardReady(card);

      final balanceAfter = card.balance + amount;
      _ensureBalanceFitsCard(balanceAfter);
      await _waitToWriteCardBalance(balanceAfter);
      await _backend.completeOperation(
        cardNumber: _cardNumber(card),
        amount: amount,
        balanceAfter: balanceAfter,
        terminalId: _terminalId(),
      );

      _addEvent(
        'Пополнено на $amount: карта ${_cardNumber(card)}. Новый баланс на карте: $balanceAfter',
      );
    });
  }

  Future<NativeCardResult> _waitForNativeCard() async {
    _native.configureKeyA(_activeKeyA, sector: 1);
    final card = await _native.waitForCard(
      shouldCancel: () => _cancelRequested,
      onWaiting: (attempt) {
        if (!mounted) return;
        setState(() {
          _status = attempt == 1
              ? 'Ожидание карты: приложите карту к PN532'
              : 'Ожидание карты: попытка $attempt';
        });
      },
    );
    setState(() {
      _lastCard = card;
    });
    return card;
  }

  Future<NativeCardResult> _waitForCardUid() async {
    final card = await _native.waitForUid(
      shouldCancel: () => _cancelRequested,
      onWaiting: (attempt) {
        if (!mounted) return;
        setState(() {
          _status = attempt == 1
              ? 'Поиск в backend: приложите карту к PN532'
              : 'Поиск в backend: ожидание карты, попытка $attempt';
        });
      },
    );
    setState(() {
      _lastCard = card;
    });
    return card;
  }

  Future<NativeCardResult> _waitForInitializeCard(
    TerminalCard backendCard,
  ) async {
    await _ensureKeyAFromBackend();
    final card = await _native.waitForInitializeCard(
      cardNumber: backendCard.cardNumber,
      ownerName: backendCard.ownerName,
      balance: backendCard.balance,
      blocked: backendCard.blocked,
      tariffType: 0,
      shouldCancel: () => _cancelRequested,
      onWaiting: (attempt) {
        if (!mounted) return;
        setState(() {
          _status = attempt == 1
              ? 'Запись карты: приложите физическую карту к PN532'
              : 'Запись карты: ожидание, попытка $attempt';
        });
      },
    );
    setState(() {
      _lastCard = card;
    });
    return card;
  }

  Future<void> _ensureKeyAFromBackend({bool force = false}) async {
    if (_keyALoadedFromBackend && !force) {
      _native.configureKeyA(_activeKeyA, sector: 1);
      return;
    }
    final keyA = await _backend.loadKeyA(sector: 1);
    _native.configureKeyA(keyA, sector: 1);
    if (!mounted) return;
    setState(() {
      _activeKeyA = keyA;
      _keyALoadedFromBackend = true;
    });
  }

  Future<void> _waitToWriteCardBalance(int balance) async {
    await _native.waitForWriteBalance(
      balance,
      shouldCancel: () => _cancelRequested,
      onWaiting: (attempt) {
        if (!mounted) return;
        setState(() {
          _status = attempt == 1
              ? 'Запись баланса: приложите карту к PN532'
              : 'Запись баланса: ожидание карты, попытка $attempt';
        });
      },
    );
  }

  void _ensureNativeCardReady(NativeCardResult card) {
    if (!card.initialized) {
      throw StateError('Сектор данных карты не инициализирован');
    }
    if (!card.checksumValid) {
      throw StateError('Контрольная сумма данных карты неверная');
    }
    if (card.blocked) {
      throw StateError('Карта ${_cardNumber(card)} заблокирована');
    }
  }

  String _cardNumber(NativeCardResult card) {
    return card.cardNumber.isNotEmpty ? card.cardNumber : card.uid;
  }

  int? _amount() {
    final value = int.tryParse(_amountController.text.trim());
    if (value == null || value <= 0) {
      setState(() {
        _status = 'Введите сумму больше 0';
      });
      return null;
    }
    return value;
  }

  int _terminalId() {
    final value = int.tryParse(_terminalIdController.text.trim());
    if (value == null || value <= 0) {
      throw StateError('Укажите terminal_id больше 0');
    }
    return value;
  }

  void _ensureBalanceFitsCard(int balance) {
    if (balance < 0 || balance > _maxCardBalance) {
      throw StateError(
        'Баланс $balance вне допустимого диапазона карты (0..$_maxCardBalance)',
      );
    }
  }

  Future<void> _run(String status, Future<void> Function() action) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _cancelRequested = false;
      _status = status;
    });

    try {
      await action();
      setState(() {
        _status = 'Готово';
      });
    } on Object catch (error) {
      setState(() {
        _status = error.toString();
      });
      _addEvent('Ошибка: $error');
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
          _cancelRequested = false;
        });
      }
    }
  }

  void _cancelOperation() {
    if (!_busy) return;
    setState(() {
      _cancelRequested = true;
      _status = 'Отменяем ожидание карты...';
    });
  }

  void _addEvent(String event) {
    setState(() {
      _events.insert(
        0,
        '${DateTime.now().toLocal().toString().split('.').first} - $event',
      );
      if (_events.length > 30) _events.removeLast();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Терминал транспортной карты')),
      body: Padding(
        padding: const EdgeInsets.all(20),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SizedBox(
              width: 420,
              child: ListView(
                children: [
                  _SettingsCard(
                    apiBaseController: _apiBaseController,
                    tokenController: _tokenController,
                    terminalIdController: _terminalIdController,
                  ),
                  const SizedBox(height: 16),
                  _OperationCard(
                    amountController: _amountController,
                    busy: _busy,
                    onReadBalance: _readBalance,
                    onShowCardInfo: _showCardInfo,
                    onInitializeCard: _initializeCardFromBackend,
                    onDebit: _debit,
                    onTopUp: _topUp,
                    onCancel: _cancelOperation,
                  ),
                ],
              ),
            ),
            const SizedBox(width: 20),
            Expanded(
              child: _StatusCard(
                status: _status,
                lastCard: _lastCard,
                events: _events,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _SettingsCard extends StatelessWidget {
  const _SettingsCard({
    required this.apiBaseController,
    required this.tokenController,
    required this.terminalIdController,
  });

  final TextEditingController apiBaseController;
  final TextEditingController tokenController;
  final TextEditingController terminalIdController;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text('Настройки', style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: 12),
            TextField(
              controller: apiBaseController,
              decoration: const InputDecoration(
                labelText: 'Backend API',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: tokenController,
              decoration: const InputDecoration(
                labelText: 'JWT token из backend',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: terminalIdController,
              keyboardType: TextInputType.number,
              decoration: const InputDecoration(
                labelText: 'terminal_id',
                border: OutlineInputBorder(),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _OperationCard extends StatelessWidget {
  const _OperationCard({
    required this.amountController,
    required this.busy,
    required this.onReadBalance,
    required this.onShowCardInfo,
    required this.onInitializeCard,
    required this.onDebit,
    required this.onTopUp,
    required this.onCancel,
  });

  final TextEditingController amountController;
  final bool busy;
  final VoidCallback onReadBalance;
  final VoidCallback onShowCardInfo;
  final VoidCallback onInitializeCard;
  final VoidCallback onDebit;
  final VoidCallback onTopUp;
  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text('Операции', style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: 12),
            FilledButton(
              onPressed: busy ? null : onInitializeCard,
              child: const Text('Найти карту в backend и записать её'),
            ),
            const Divider(height: 28),
            TextField(
              controller: amountController,
              keyboardType: TextInputType.number,
              decoration: const InputDecoration(
                labelText: 'Сумма для списания/пополнения',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            FilledButton(
              onPressed: busy ? null : onReadBalance,
              child: const Text('Посмотреть баланс'),
            ),
            const SizedBox(height: 8),
            FilledButton.tonal(
              onPressed: busy ? null : onShowCardInfo,
              child: const Text('Показать всю информацию с карты'),
            ),
            const SizedBox(height: 8),
            FilledButton(
              onPressed: busy ? null : onDebit,
              child: const Text('Списать деньги'),
            ),
            const SizedBox(height: 8),
            FilledButton.tonal(
              onPressed: busy ? null : onTopUp,
              child: const Text('Пополнить деньги'),
            ),
            if (busy) ...[
              const SizedBox(height: 8),
              OutlinedButton(
                onPressed: onCancel,
                child: const Text('Отменить ожидание'),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _StatusCard extends StatelessWidget {
  const _StatusCard({
    required this.status,
    required this.lastCard,
    required this.events,
  });

  final String status;
  final NativeCardResult? lastCard;
  final List<String> events;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Состояние', style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: 12),
            Text(status),
            if (lastCard != null) ...[
              const SizedBox(height: 8),
              Text('Последний UID: ${lastCard!.uid}'),
              Text(
                'Номер карты: ${lastCard!.cardNumber.isEmpty ? '-' : lastCard!.cardNumber}',
              ),
              Text(
                'Владелец: ${lastCard!.ownerName.isEmpty ? '-' : lastCard!.ownerName}',
              ),
              Text('Баланс на карте: ${lastCard!.balance}'),
              Text('Заблокирована: ${lastCard!.blocked ? 'да' : 'нет'}'),
              Text('Сектор данных: ${lastCard!.sector}'),
              Text(
                'Данные инициализированы: ${lastCard!.initialized ? 'да' : 'нет'}',
              ),
              Text('Checksum: ${lastCard!.checksumValid ? 'ok' : 'ошибка'}'),
              Text('Счётчик операций: ${lastCard!.transactionCounter}'),
              if (lastCard!.message.isNotEmpty)
                Text('Native: ${lastCard!.message}'),
              if (lastCard!.rawBlocks.isNotEmpty) ...[
                const SizedBox(height: 8),
                SelectableText(lastCard!.rawBlocks),
              ],
            ],
            const Divider(height: 32),
            Text('Журнал', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            Expanded(
              child: events.isEmpty
                  ? const Text('Событий пока нет')
                  : ListView.separated(
                      itemCount: events.length,
                      separatorBuilder: (_, _) => const SizedBox(height: 8),
                      itemBuilder: (context, index) =>
                          _JournalEntryTile(entry: events[index]),
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

class _JournalEntryTile extends StatelessWidget {
  const _JournalEntryTile({required this.entry});

  final String entry;

  @override
  Widget build(BuildContext context) {
    final parts = entry.split(' - ');
    final hasTimestamp = parts.length > 1;
    final time = hasTimestamp ? parts.first : '';
    final message = hasTimestamp ? parts.sublist(1).join(' - ') : entry;
    final type = _eventType(message);
    final details = _eventDetails(message);
    final colorScheme = Theme.of(context).colorScheme;
    final typeColor = switch (type) {
      'Ошибка' => colorScheme.error,
      'Успех' => Colors.green.shade700,
      'Ожидание' => Colors.orange.shade700,
      _ => colorScheme.primary,
    };

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerHighest,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  time.isEmpty ? '--:--:--' : time,
                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: colorScheme.primary,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                decoration: BoxDecoration(
                  color: typeColor.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(999),
                ),
                child: Text(
                  type,
                  style: Theme.of(context).textTheme.labelSmall?.copyWith(
                    color: typeColor,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          for (final line in details)
            Padding(
              padding: const EdgeInsets.only(bottom: 2),
              child: Text(
                '• $line',
                style: Theme.of(context).textTheme.bodyMedium,
              ),
            ),
        ],
      ),
    );
  }

  String _eventType(String message) {
    final lower = message.toLowerCase();
    if (lower.startsWith('ошибка')) return 'Ошибка';
    if (lower.contains('ожидание') || lower.contains('приложите')) return 'Ожидание';
    if (lower.contains('списано') ||
        lower.contains('пополнено') ||
        lower.contains('одобрена') ||
        lower.contains('записан на карту')) {
      return 'Успех';
    }
    return 'Инфо';
  }

  List<String> _eventDetails(String message) {
    var normalized = message.trim();
    final balanceMatch = RegExp(r'Новый баланс на карте:\s*\d+').firstMatch(normalized);
    if (balanceMatch != null) {
      final balancePart = balanceMatch.group(0)!;
      normalized = normalized.replaceFirst(balancePart, '').trim();
      if (normalized.endsWith('.')) {
        normalized = normalized.substring(0, normalized.length - 1).trim();
      }
      final baseParts = normalized
          .split(',')
          .map((part) => part.trim())
          .where((part) => part.isNotEmpty)
          .map(_capitalizeFirst)
          .toList(growable: true);
      baseParts.add(balancePart);
      return baseParts;
    }

    final pieces = normalized
        .split(',')
        .map((part) => part.trim())
        .where((part) => part.isNotEmpty)
        .map(_capitalizeFirst)
        .toList(growable: false);
    return pieces.isEmpty ? [_capitalizeFirst(normalized)] : pieces;
  }

  String _capitalizeFirst(String text) {
    if (text.isEmpty) return text;
    final first = text[0].toUpperCase();
    return '$first${text.substring(1)}';
  }
}
