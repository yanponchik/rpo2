import 'package:flutter_test/flutter_test.dart';

import 'package:terminal_app/main.dart';

void main() {
  testWidgets('terminal screen renders operations', (
    WidgetTester tester,
  ) async {
    await tester.pumpWidget(const TerminalApp());
    await tester.pumpAndSettle();

    expect(find.text('Терминал транспортной карты'), findsOneWidget);
    expect(find.text('Посмотреть баланс'), findsOneWidget);
    expect(find.text('Списать деньги'), findsOneWidget);
    expect(find.text('Пополнить деньги'), findsOneWidget);
  });
}
