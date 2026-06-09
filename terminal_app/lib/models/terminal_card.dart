class TerminalCard {
  const TerminalCard({
    required this.id,
    required this.uid,
    required this.cardNumber,
    required this.balance,
    required this.blocked,
    required this.ownerName,
    required this.keyId,
    required this.userId,
  });

  final int id;
  final String uid;
  final String cardNumber;
  final int balance;
  final bool blocked;
  final String ownerName;
  final int keyId;
  final int userId;

  factory TerminalCard.fromJson(Map<String, dynamic> json) {
    final cardNumber = (json['card_number'] ?? json['uid'] ?? '').toString();
    final uid = normalizeUid(json['uid'] ?? cardNumber);
    return TerminalCard(
      id: _asInt(json['id']),
      uid: uid,
      cardNumber: normalizeUid(cardNumber),
      balance: _asInt(json['balance']),
      blocked: json['blocked'] == true || json['blocked'] == 1,
      ownerName: (json['owner_name'] ?? '').toString(),
      keyId: _asInt(json['key_id']),
      userId: _asInt(json['user_id']),
    );
  }

  TerminalCard copyWith({int? balance}) {
    return TerminalCard(
      id: id,
      uid: uid,
      cardNumber: cardNumber,
      balance: balance ?? this.balance,
      blocked: blocked,
      ownerName: ownerName,
      keyId: keyId,
      userId: userId,
    );
  }

  Map<String, Object> toJson() {
    return {
      'id': id,
      'uid': uid,
      'card_number': cardNumber,
      'balance': balance,
      'blocked': blocked,
      'owner_name': ownerName,
      'key_id': keyId,
      'user_id': userId,
    };
  }
}

String normalizeUid(Object? value) {
  return (value ?? '')
      .toString()
      .replaceAll(RegExp(r'[^0-9a-fA-F]'), '')
      .toUpperCase();
}

int _asInt(Object? value) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  if (value is String) return int.tryParse(value.trim()) ?? 0;
  return 0;
}
