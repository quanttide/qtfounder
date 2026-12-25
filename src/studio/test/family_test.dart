import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtfounder_studio/config.dart';
import 'package:qtfounder_studio/models/family.dart';
import 'package:qtfounder_studio/repos/family_repository.dart';

http.Response jsonResponse(Object body, int status) => http.Response.bytes(
  utf8.encode(jsonEncode(body)),
  status,
  headers: {'content-type': 'application/json; charset=utf-8'},
);

void main() {
  test('Family.fromJson 对齐 provider 字段', () {
    final family = Family.fromJson({
      'id': 'fam_1',
      'name': '咱们仨',
      'members': ['我', '爸', '妈'],
      'locations': ['门口鞋柜'],
      'rooms': ['书房'],
      'areaRules': {'菜鸟驿站': '门口鞋柜'},
      'remindDeadline': true,
      'remindLocation': false,
      'remindWeather': true,
    });
    expect(family.id, 'fam_1');
    expect(family.members, ['我', '爸', '妈']);
    expect(family.areaRules['菜鸟驿站'], '门口鞋柜');
    expect(family.remindDeadline, isTrue);
    expect(family.remindLocation, isFalse);
    expect(family.remindWeather, isTrue);
  });

  test('FamilyEvent.fromJson 用 t 存时间', () {
    final event = FamilyEvent.fromJson({
      't': '昨天 16:18',
      'actor': '妈',
      'text': '红糖到了',
      'source': 'chat_paste',
    });
    expect(event.time, '昨天 16:18');
    expect(event.actor, '妈');
    expect(event.text, '红糖到了');
    expect(event.source, 'chat_paste');
  });

  test('FamilyRepository 带令牌读家庭列表', () async {
    final client = MockClient((request) async {
      expect(request.url.toString(), 'https://example.com/family/families');
      expect(request.headers['Authorization'], 'Bearer qtpat_test');
      return jsonResponse({
        'families': [
          {
            'id': 'fam_1',
            'name': '咱们仨',
            'members': ['我'],
            'locations': [],
            'rooms': [],
            'areaRules': {},
            'remindDeadline': false,
            'remindLocation': false,
            'remindWeather': false,
          },
        ],
        'count': 1,
      }, 200);
    });
    final repo = FamilyRepository(
      config: const AppConfig(
        baseUrl: 'https://example.com/',
        token: 'qtpat_test',
      ),
      client: client,
    );
    final families = await repo.fetchFamilies();
    expect(families, hasLength(1));
    expect(families.first.name, '咱们仨');
  });

  test('FamilyRepository 读事件并按 t 映射时间', () async {
    final client = MockClient((request) async {
      expect(
        request.url.toString(),
        'https://example.com/family/families/fam_1/events',
      );
      return jsonResponse({
        'familyId': 'fam_1',
        'events': [
          {'t': '今天 09:00', 'actor': '爸', 'text': '快递到了'},
        ],
        'count': 1,
      }, 200);
    });
    final repo = FamilyRepository(
      config: const AppConfig(
        baseUrl: 'https://example.com',
        token: 'qtpat_test',
      ),
      client: client,
    );
    final events = await repo.fetchEvents('fam_1');
    expect(events, hasLength(1));
    expect(events.first.time, '今天 09:00');
    expect(events.first.actor, '爸');
  });

  test('FamilyRepository 追加事件', () async {
    final client = MockClient((request) async {
      expect(request.method, 'POST');
      expect(
        request.url.toString(),
        'https://example.com/family/families/fam_1/events',
      );
      expect(request.headers['Authorization'], 'Bearer qtpat_test');
      expect(jsonDecode(request.body), {'text': '取回快递', 'actor': '我'});
      return jsonResponse({
        't': '2026-12-25 10:00',
        'actor': '我',
        'text': '取回快递',
      }, 201);
    });
    final repo = FamilyRepository(
      config: const AppConfig(
        baseUrl: 'https://example.com',
        token: 'qtpat_test',
      ),
      client: client,
    );
    final event = await repo.addEvent('fam_1', ' 取回快递 ', actor: '我');
    expect(event.time, '2026-12-25 10:00');
    expect(event.actor, '我');
    expect(event.text, '取回快递');
  });

  test('FamilyRepository 读当日天气与穿衣建议', () async {
    final client = MockClient((request) async {
      expect(request.url.toString(), 'https://example.com/weather/today');
      expect(request.headers['Authorization'], 'Bearer qtpat_test');
      return jsonResponse({
        'date': '2026-12-25',
        'location': '上海',
        'weather': {
          'tempMin': 1.5,
          'tempMax': 7.9,
          'precipitationProbability': 100,
          'windSpeedMax': 19.6,
          'uvIndexMax': 4,
          'weatherCode': 55,
          'description': '毛毛雨',
        },
        'advice': {
          'level': '寒冷',
          'items': ['厚外套', '带伞'],
          'reason': '降水概率 100%',
          'text': '今天毛毛雨，2~8°C，建议厚外套、带伞。',
        },
        'stale': false,
        'fetchedAt': '2026-12-25T08:00:00+08:00',
      }, 200);
    });
    final repo = FamilyRepository(
      config: const AppConfig(
        baseUrl: 'https://example.com',
        token: 'qtpat_test',
      ),
      client: client,
    );
    final snapshot = await repo.fetchWeatherToday();
    expect(snapshot.location, '上海');
    expect(snapshot.weather.tempMax, 7.9);
    expect(snapshot.weather.description, '毛毛雨');
    expect(snapshot.advice.items, ['厚外套', '带伞']);
    expect(snapshot.stale, isFalse);
  });

  test('FamilyRepository 部分更新提醒开关', () async {
    final client = MockClient((request) async {
      expect(request.method, 'PUT');
      expect(
        request.url.toString(),
        'https://example.com/family/families/fam_1',
      );
      expect(jsonDecode(request.body), {'remindWeather': true});
      return jsonResponse({
        'id': 'fam_1',
        'name': '咱们乞',
        'members': ['我'],
        'locations': [],
        'rooms': [],
        'areaRules': {},
        'remindDeadline': false,
        'remindLocation': false,
        'remindWeather': true,
      }, 200);
    });
    final repo = FamilyRepository(
      config: const AppConfig(
        baseUrl: 'https://example.com',
        token: 'qtpat_test',
      ),
      client: client,
    );
    final updated = await repo.updateFamily('fam_1', remindWeather: true);
    expect(updated.remindWeather, isTrue);
  });

  test('FamilyRepository 新建家庭', () async {
    final client = MockClient((request) async {
      expect(request.url.toString(), 'https://example.com/family/families');
      expect(request.method, 'POST');
      expect(request.headers['Authorization'], 'Bearer qtpat_test');
      expect(request.headers['Content-Type'], 'application/json');
      expect(request.body, '{"name":"咱们仨"}');
      return jsonResponse({
        'id': 'fam_1',
        'name': '咱们仨',
        'members': <String>[],
        'locations': <String>[],
        'rooms': <String>[],
        'areaRules': <String, String>{},
        'remindDeadline': false,
        'remindLocation': false,
        'remindWeather': false,
      }, 201);
    });
    final repo = FamilyRepository(
      config: const AppConfig(
        baseUrl: 'https://example.com',
        token: 'qtpat_test',
      ),
      client: client,
    );
    final family = await repo.createFamily(' 咱们仨 ');
    expect(family.id, 'fam_1');
    expect(family.name, '咱们仨');
  });

  test('FamilyRepository 按 provider 错误体抛 ProviderException', () async {
    final client = MockClient((request) async {
      return jsonResponse({
        'error': {'code': 'authorization_required', 'message': '未登录或凭据无效'},
      }, 401);
    });
    final repo = FamilyRepository(
      config: const AppConfig(baseUrl: 'https://example.com', token: 'bad'),
      client: client,
    );
    await expectLater(
      repo.fetchFamilies(),
      throwsA(
        isA<ProviderException>()
            .having((e) => e.code, 'code', 'authorization_required')
            .having((e) => e.message, 'message', '未登录或凭据无效'),
      ),
    );
  });
}
