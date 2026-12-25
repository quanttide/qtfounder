import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:qtfounder_studio/config.dart';
import 'package:qtfounder_studio/main.dart';
import 'package:qtfounder_studio/models/family.dart';
import 'package:qtfounder_studio/repos/family_repository.dart';

class _FakeFamilySource implements FamilySource {
  _FakeFamilySource(this.families, {this.events = const [], this.error});

  final List<Family> families;
  final List<FamilyEvent> events;
  final Object? error;
  final List<FamilyEvent> added = [];

  @override
  Future<List<Family>> fetchFamilies() async {
    if (error != null) {
      throw error!;
    }
    return families;
  }

  @override
  Future<List<FamilyEvent>> fetchEvents(String familyId) async => events;

  @override
  Future<FamilyEvent> addEvent(
    String familyId,
    String text, {
    String? actor,
    String? source,
  }) async {
    final created = FamilyEvent(
      time: '刚刚',
      actor: actor,
      text: text,
      source: source,
    );
    added.add(created);
    return created;
  }
}

Family _family() => const Family(
  id: 'fam_1',
  name: '咱们仨',
  members: ['我', '爸', '妈'],
  locations: ['门口鞋柜'],
  rooms: ['书房'],
  areaRules: {'菜鸟驿站': '门口鞋柜'},
  remindDeadline: true,
  remindLocation: false,
  remindWeather: true,
);

void main() {
  testWidgets('无令牌时提示如何提供令牌', (tester) async {
    await tester.pumpWidget(
      const StudioApp(
        config: AppConfig(baseUrl: 'https://example.com', token: ''),
      ),
    );
    expect(find.textContaining('需要身份令牌'), findsOneWidget);
  });

  testWidgets('首屏展示家人、收纳与动态', (tester) async {
    final source = _FakeFamilySource(
      [_family()],
      events: const [FamilyEvent(time: '昨天 16:18', actor: '妈', text: '红糖到了')],
    );
    await tester.pumpWidget(
      StudioApp(
        config: const AppConfig(
          baseUrl: 'https://example.com',
          token: 'qtpat_test',
        ),
        source: source,
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('咱们仨'), findsOneWidget);
    expect(find.text('我'), findsOneWidget);
    expect(find.text('爸'), findsOneWidget);
    expect(find.text('妈'), findsOneWidget);
    expect(find.text('收纳房间：书房'), findsOneWidget);
    expect(find.textContaining('昨天 16:18 · 妈：红糖到了'), findsOneWidget);
  });

  testWidgets('记一条事件会调用 addEvent 并显示', (tester) async {
    final source = _FakeFamilySource([_family()]);
    await tester.pumpWidget(
      StudioApp(
        config: const AppConfig(
          baseUrl: 'https://example.com',
          token: 'qtpat_test',
        ),
        source: source,
      ),
    );
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.byType(TextField).at(0));
    await tester.enterText(find.byType(TextField).at(0), '我');
    await tester.ensureVisible(find.byType(TextField).at(1));
    await tester.enterText(find.byType(TextField).at(1), '取回快递');
    await tester.ensureVisible(find.widgetWithText(FilledButton, '记一条'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, '记一条'));
    await tester.pumpAndSettle();

    expect(source.added, hasLength(1));
    expect(source.added.first.text, '取回快递');
    expect(source.added.first.actor, '我');
    expect(find.textContaining('刚刚 · 我：取回快递'), findsOneWidget);
  });

  testWidgets('provider 错误按统一错误体展示', (tester) async {
    final source = _FakeFamilySource(
      [],
      error: const ProviderException('authorization_required', '未登录或凭据无效'),
    );
    await tester.pumpWidget(
      StudioApp(
        config: const AppConfig(baseUrl: 'https://example.com', token: 'bad'),
        source: source,
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('连不上 provider'), findsOneWidget);
    expect(find.text('未登录或凭据无效（authorization_required）'), findsOneWidget);
  });
}
