import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtfounder_studio/config.dart';
import 'package:qtfounder_studio/repos/auth_repository.dart';
import 'package:qtfounder_studio/token_store.dart';

const _config = AppConfig(
  baseUrl: 'https://example.com',
  authBaseUrl: 'https://auth.example.com/qtcloud-auth/',
  token: '',
);

http.Response jsonResponse(Object body, int status) => http.Response.bytes(
  utf8.encode(jsonEncode(body)),
  status,
  headers: {'content-type': 'application/json; charset=utf-8'},
);

void main() {
  test('login 走 /oauth/token 密码模式并把 access_token 存本机', () async {
    final store = MemoryTokenStore();
    final client = MockClient((request) async {
      expect(
        request.url.toString(),
        'https://auth.example.com/qtcloud-auth/oauth/token',
      );
      expect(request.method, 'POST');
      expect(
        request.headers['Content-Type'],
        'application/x-www-form-urlencoded',
      );
      expect(
        request.body,
        'grant_type=password&username=alice&password=s3cret',
      );
      return jsonResponse({
        'access_token': 'at_1',
        'token_type': 'Bearer',
        'expires_in': 604800,
        'refresh_token': 'rt_1',
      }, 200);
    });
    final auth = AuthRepository(config: _config, store: store, client: client);

    final token = await auth.login(username: 'alice', password: 's3cret');

    expect(token, 'at_1');
    expect(await store.read(), 'at_1');
    expect(await auth.token(), 'at_1');
    expect(await auth.hasToken(), isTrue);
  });

  test('login 无效凭据按 invalid_grant 提示用户名或密码错误', () async {
    final store = MemoryTokenStore();
    final client = MockClient(
      (_) async => jsonResponse({
        'error': 'invalid_grant',
        'error_description': 'The provided authorization grant is invalid',
      }, 400),
    );
    final auth = AuthRepository(config: _config, store: store, client: client);

    await expectLater(
      auth.login(username: 'alice', password: 'wrong'),
      throwsA(
        isA<AuthException>().having(
          (error) => error.message,
          'message',
          '用户名或密码错误',
        ),
      ),
    );
    expect(await store.read(), '');
  });

  test('login 非 JSON 错误体按状态码兜底', () async {
    final store = MemoryTokenStore();
    final client = MockClient((_) async => http.Response('bad gateway', 502));
    final auth = AuthRepository(config: _config, store: store, client: client);

    await expectLater(
      auth.login(username: 'alice', password: 's3cret'),
      throwsA(
        isA<AuthException>().having(
          (error) => error.message,
          'message',
          '登录失败（HTTP 502）',
        ),
      ),
    );
  });

  test('login 成功体缺 access_token 报错且不落盘', () async {
    final store = MemoryTokenStore();
    final client = MockClient(
      (_) async => jsonResponse({'token_type': 'Bearer'}, 200),
    );
    final auth = AuthRepository(config: _config, store: store, client: client);

    await expectLater(
      auth.login(username: 'alice', password: 's3cret'),
      throwsA(isA<AuthException>()),
    );
    expect(await store.read(), '');
  });

  test('logout 清掉本机令牌', () async {
    final store = MemoryTokenStore('at_1');
    final auth = AuthRepository(config: _config, store: store);
    await auth.logout();
    expect(await store.read(), '');
    expect(await auth.hasToken(), isFalse);
  });
}
