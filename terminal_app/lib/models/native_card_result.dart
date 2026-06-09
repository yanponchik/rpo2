class NativeCardResult {
  const NativeCardResult({
    required this.uid,
    required this.cardNumber,
    required this.ownerName,
    required this.balance,
    required this.blocked,
    required this.initialized,
    required this.checksumValid,
    required this.sector,
    required this.tariffType,
    required this.transactionCounter,
    required this.rawBlocks,
    required this.message,
  });

  final String uid;
  final String cardNumber;
  final String ownerName;
  final int balance;
  final bool blocked;
  final bool initialized;
  final bool checksumValid;
  final int sector;
  final int tariffType;
  final int transactionCounter;
  final String rawBlocks;
  final String message;
}
