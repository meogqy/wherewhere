import 'package:flutter_test/flutter_test.dart';
import 'package:wherewhere/main.dart';

void main() {
  testWidgets('App boots auth screen', (WidgetTester tester) async {
    await tester.pumpWidget(const WhereWhereApp());
    expect(find.text('wherewhere'), findsOneWidget);
    expect(find.text('Sign in'), findsOneWidget);
  });
}
