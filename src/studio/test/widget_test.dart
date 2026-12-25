import 'package:flutter_test/flutter_test.dart';

import 'package:qtfounder_studio/config.dart';
import 'package:qtfounder_studio/main.dart';
import 'package:qtfounder_studio/models/family.dart';
import 'package:qtfounder_studio/repos/family_repository.dart';

class _FakeFamilySource implements FamilySource {
  _FakeFamilySource(this.families, {this.error});

  final List<Family> families;
  final Object? error;

  @override
  Future<List<Family>> fetchFamilies() async {
    if (error != null) {
      throw error!;
    }
    return families;
  }

  @override
  Future<List<FamilyEvent>> fetchEvents(String familyId) async => const [];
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

  testWidgets('带令牌时展示 provider 返回的家庭', (tester) async {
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
    expect(find.text('咱们仨'), findsOneWidget);
    expect(find.text('成员：我、爸、妈'), findsOneWidget);
    expect(find.textContaining('天气穿衣 开'), findsOneWidget);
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
