import 'dart:convert';

import 'package:http/http.dart' as http;

import '../config.dart';
import '../token_store.dart';

/// 登录失败：`message` 可直接展示给用户。
class AuthException implements Exception {
  const AuthException(this.message);

  final String message;

  @override
  String toString() => message;
}

/// 账号系统接入：用身份云 qtcloud-auth 的 OAuth 密码模式登录换取 access_token。
///
/// 令牌只存本机（shared_preferences，Web 端落浏览器 localStorage），
/// provider 调用统一带 `Authorization: Bearer <token>`；本端不存账号数据。
class AuthRepository {
  AuthRepository({required this.config, TokenStore? store, http.Client? client})
    : _store = store ?? PrefsTokenStore(),
      _client = client ?? http.Client();

  final AppConfig config;
  final TokenStore _store;
  final http.Client _client;

  /// 本机已登录的访问令牌；未登录为空串。
  Future<String> token() => _store.read();

  Future<bool> hasToken() async => (await _store.read()).isNotEmpty;

  /// 用用户名/手机号 + 密码登录：`POST {authBase}/oauth/token`（grant_type=password）。
  ///
  /// 成功后把 access_token 存本机并返回它；失败抛 [AuthException]。
  Future<String> login({
    required String username,
    required String password,
  }) async {
    final response = await _client
        .post(
          Uri.parse('${config.normalizedAuthBaseUrl}/oauth/token'),
          headers: const {'Content-Type': 'application/x-www-form-urlencoded'},
          body: {
            'grant_type': 'password',
            'username': username,
            'password': password,
          },
        )
        .timeout(const Duration(seconds: 15));
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw AuthException(_errorMessage(response));
    }
    dynamic payload;
    try {
      payload = jsonDecode(utf8.decode(response.bodyBytes));
    } catch (_) {
      throw const AuthException('登录失败：认证服务响应不是合法 JSON');
    }
    final accessToken = payload is Map ? payload['access_token'] : null;
    if (accessToken is! String || accessToken.isEmpty) {
      throw const AuthException('登录失败：认证服务未返回 access_token');
    }
    await _store.write(accessToken);
    return accessToken;
  }

  /// 退出登录：清掉本机令牌。
  Future<void> logout() => _store.clear();

  String _errorMessage(http.Response response) {
    try {
      final payload = jsonDecode(utf8.decode(response.bodyBytes));
      if (payload is Map) {
        final error = payload['error'];
        if (error == 'invalid_grant') {
          return '用户名或密码错误';
        }
        final description = payload['error_description'];
        if (description is String && description.isNotEmpty) {
          return description;
        }
        if (error is String && error.isNotEmpty) {
          return error;
        }
      }
    } catch (_) {
      // 非 JSON 错误体按状态码兜底
    }
    return '登录失败（HTTP ${response.statusCode}）';
  }
}
