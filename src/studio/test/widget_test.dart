import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtfounder_studio/config.dart';
import 'package:qtfounder_studio/main.dart';
import 'package:qtfounder_studio/models/family.dart';
import 'package:qtfounder_studio/models/weather.dart';
import 'package:qtfounder_studio/repos/auth_repository.dart';
import 'package:qtfounder_studio/repos/family_repository.dart';
import 'package:qtfounder_studio/screens/home_screen.dart';
import 'package:qtfounder_studio/screens/weather_screen.dart';
import 'package:qtfounder_studio/token_store.dart';

class _FakeFamilySource implements FamilySource {
  _FakeFamilySource(List<Family> families, {this.events = const [], this.error})
    : families = List.of(families);

  final List<Family> families;
  final List<FamilyEvent> events;
  final Object? error;
  final List<FamilyEvent> added = [];
  final List<Map<String, bool?>> updates = [];
  final List<String> createdNames = [];

  @override
  Future<List<Family>> fetchFamilies() async {
    if (error != null) {
      throw error!;
    }
    return families;
  }

  @override
  Future<Family> createFamily(String name) async {
    createdNames.add(name);
    final created = Family(
      id: 'fam_new',
      name: name,
      members: const [],
      locations: const [],
      rooms: const [],
      areaRules: const {},
      remindDeadline: false,
      remindLocation: false,
      remindWeather: false,
    );
    families.add(created);
    return created;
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

  @override
  Future<WeatherSnapshot> fetchWeatherToday() async => _weatherSnapshot();

  @override
  Future<Family> updateFamily(
    String familyId, {
    bool? remindDeadline,
    bool? remindLocation,
    bool? remindWeather,
  }) async {
    updates.add({
      'deadline': remindDeadline,
      'location': remindLocation,
      'weather': remindWeather,
    });
    final current = families.firstWhere(
      (item) => item.id == familyId,
      orElse: _family,
    );
    return Family(
      id: current.id,
      name: current.name,
      members: current.members,
      locations: current.locations,
      rooms: current.rooms,
      areaRules: current.areaRules,
      remindDeadline: remindDeadline ?? current.remindDeadline,
      remindLocation: remindLocation ?? current.remindLocation,
      remindWeather: remindWeather ?? current.remindWeather,
    );
  }
}

WeatherSnapshot _weatherSnapshot() => const WeatherSnapshot(
  date: '2026-12-25',
  location: '上海',
  weather: WeatherDaily(
    tempMin: 1.5,
    tempMax: 7.9,
    precipitationProbability: 100,
    windSpeedMax: 19.6,
    uvIndexMax: 4,
    weatherCode: 55,
    description: '毛毛雨',
  ),
  advice: WeatherAdvice(
    level: '寒冷',
    items: ['厚外套', '带伞'],
    reason: '降水概率 100%',
    text: '今天毛毛雨，2~8°C，建议厚外套、带伞。',
  ),
  stale: false,
  fetchedAt: '2026-12-25T08:00:00+08:00',
);

Future<void> _setViewSize(WidgetTester tester) async {
  tester.view.physicalSize = const Size(1000, 2000);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Future<void> _pumpHome(WidgetTester tester, FamilySource source) async {
  await _setViewSize(tester);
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

const _authConfig = AppConfig(
  baseUrl: 'https://example.com',
  authBaseUrl: 'https://auth.example.com/qtcloud-auth',
  token: '',
);

AuthRepository _auth(MemoryTokenStore store) => AuthRepository(
  config: _authConfig,
  store: store,
  client: MockClient((request) async {
    expect(
      request.url.toString(),
      'https://auth.example.com/qtcloud-auth/oauth/token',
    );
    expect(
      request.headers['Content-Type'],
      'application/x-www-form-urlencoded',
    );
    expect(request.body, contains('grant_type=password'));
    expect(request.body, contains('username=alice'));
    expect(request.body, contains('password=s3cret'));
    return http.Response(
      jsonEncode({
        'access_token': 'at_1',
        'token_type': 'Bearer',
        'expires_in': 604800,
      }),
      200,
      headers: {'content-type': 'application/json; charset=utf-8'},
    );
  }),
);

void main() {
  testWidgets('未登录时展示账号登录页，登录成功后进入首屏', (tester) async {
    await _setViewSize(tester);
    final store = MemoryTokenStore();
    final source = _FakeFamilySource([_family()]);
    await tester.pumpWidget(
      StudioApp(
        config: _authConfig,
        source: source,
        tokenStore: store,
        auth: _auth(store),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.widgetWithText(FilledButton, '登录'), findsOneWidget);

    await tester.enterText(find.byType(TextField).at(0), 'alice');
    await tester.enterText(find.byType(TextField).at(1), 's3cret');
    await tester.tap(find.widgetWithText(FilledButton, '登录'));
    await tester.pumpAndSettle();

    expect(await store.read(), 'at_1');
    expect(find.text('咱们仨'), findsOneWidget);
  });

  testWidgets('本机已存令牌时直接进入首屏', (tester) async {
    await _setViewSize(tester);
    final store = MemoryTokenStore('qtpat_stored');
    await tester.pumpWidget(
      StudioApp(
        config: _authConfig,
        source: _FakeFamilySource([_family()]),
        tokenStore: store,
        auth: _auth(store),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('咱们仨'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, '登录'), findsNothing);
  });

  testWidgets('退出登录会清掉本机令牌并回到登录页', (tester) async {
    await _setViewSize(tester);
    final store = MemoryTokenStore('qtpat_stored');
    await tester.pumpWidget(
      StudioApp(
        config: _authConfig,
        source: _FakeFamilySource([_family()]),
        tokenStore: store,
        auth: _auth(store),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('退出登录'));
    await tester.pumpAndSettle();

    expect(await store.read(), '');
    expect(find.widgetWithText(FilledButton, '登录'), findsOneWidget);
  });

  testWidgets('侧边栏导航：家庭记忆 / 今天穿什么', (tester) async {
    await _setViewSize(tester);
    final store = MemoryTokenStore('qtpat_stored');
    await tester.pumpWidget(
      StudioApp(
        config: _authConfig,
        source: _FakeFamilySource([_family()]),
        tokenStore: store,
        auth: _auth(store),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('家庭'), findsOneWidget);
    expect(tester.widget<IndexedStack>(find.byType(IndexedStack)).index, 0);

    await tester.tap(find.widgetWithText(InkWell, '今天穿什么'));
    await tester.pumpAndSettle();
    expect(tester.widget<IndexedStack>(find.byType(IndexedStack)).index, 1);
    expect(
      find.descendant(
        of: find.byType(WeatherScreen),
        matching: find.text('等级：寒冷；厚外套、带伞'),
      ),
      findsOneWidget,
    );

    await tester.tap(find.widgetWithText(InkWell, '家庭记忆'));
    await tester.pumpAndSettle();
    expect(tester.widget<IndexedStack>(find.byType(IndexedStack)).index, 0);
  });

  testWidgets('没有家庭时可新建家庭并进入首屏', (tester) async {
    await _setViewSize(tester);
    final store = MemoryTokenStore('at_1');
    final source = _FakeFamilySource([]);
    await tester.pumpWidget(
      StudioApp(
        config: _authConfig,
        source: source,
        tokenStore: store,
        auth: _auth(store),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('还没有家庭'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, '新建家庭'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), '咱们仨');
    await tester.tap(find.widgetWithText(FilledButton, '创建'));
    await tester.pumpAndSettle();

    expect(source.createdNames, ['咱们仨']);
    expect(find.text('咱们仨'), findsOneWidget);
  });

  testWidgets('首屏展示家人、收纳与动态', (tester) async {
    final source = _FakeFamilySource(
      [_family()],
      events: const [FamilyEvent(time: '昨天 16:18', actor: '妈', text: '红糖到了')],
    );
    await _pumpHome(tester, source);
    expect(find.text('咱们仨'), findsOneWidget);
    expect(find.text('我'), findsOneWidget);
    expect(find.text('爸'), findsOneWidget);
    expect(find.text('妈'), findsOneWidget);
    expect(find.text('收纳房间：书房'), findsOneWidget);
    expect(find.textContaining('昨天 16:18 · 妈：红糖到了'), findsOneWidget);
    expect(
      find.descendant(
        of: find.byType(HomeScreen),
        matching: find.textContaining('今天穿什么'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byType(HomeScreen),
        matching: find.text('等级：寒冷；厚外套、带伞'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byType(HomeScreen),
        matching: find.text('依据：降水概率 100%'),
      ),
      findsOneWidget,
    );
  });

  testWidgets('记一条事件会调用 addEvent 并显示', (tester) async {
    final source = _FakeFamilySource([_family()]);
    await _pumpHome(tester, source);

    await tester.enterText(find.byType(TextField).at(0), '我');
    await tester.enterText(find.byType(TextField).at(1), '取回快递');
    await tester.tap(find.widgetWithText(FilledButton, '记一条'));
    await tester.pumpAndSettle();

    expect(source.added, hasLength(1));
    expect(source.added.first.text, '取回快递');
    expect(source.added.first.actor, '我');
    expect(find.textContaining('刚刚 · 我：取回快递'), findsOneWidget);
  });

  testWidgets('切换天气穿衣提醒会调 updateFamily', (tester) async {
    final source = _FakeFamilySource([_family()]);
    await _pumpHome(tester, source);
    await tester.tap(find.widgetWithText(SwitchListTile, '天气穿衣提醒'));
    await tester.pumpAndSettle();
    expect(source.updates, hasLength(1));
    expect(source.updates.first['weather'], isFalse);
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
    expect(find.widgetWithText(OutlinedButton, '重新登录'), findsOneWidget);
  });
}
