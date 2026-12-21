import 'package:flutter_test/flutter_test.dart';

import 'package:qtfounder_studio/main.dart';

void main() {
  testWidgets('入口可渲染，说明端位尚未重设', (WidgetTester tester) async {
    await tester.pumpWidget(const StudioApp());

    expect(find.text('家庭记忆的桌面端尚未重设'), findsOneWidget);
  });
}
