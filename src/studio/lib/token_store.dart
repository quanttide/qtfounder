import 'package:shared_preferences/shared_preferences.dart';

/// 访问令牌的本机持久化。
///
/// Web 端由 shared_preferences 落到浏览器 localStorage；桌面端落本地偏好设置。
/// 令牌只在账号登录成功时写入，不随构建产物下发。
abstract class TokenStore {
  Future<String> read();

  Future<void> write(String token);

  Future<void> clear();
}

/// 正式实现：shared_preferences。
class PrefsTokenStore implements TokenStore {
  /// 键名照 qtclass 的 `qtclass_token` 惯例；换新键不复用 alpha.4 粘贴令牌的旧键，
  /// 避免旧写入的本机令牌绕过登录页。
  static const _key = 'qtfounder_token';

  @override
  Future<String> read() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString(_key) ?? '';
  }

  @override
  Future<void> write(String token) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_key, token);
  }

  @override
  Future<void> clear() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_key);
  }
}

/// 测试用内存实现。
class MemoryTokenStore implements TokenStore {
  MemoryTokenStore([this._value = '']);

  String _value;

  @override
  Future<String> read() async => _value;

  @override
  Future<void> write(String token) async {
    _value = token;
  }

  @override
  Future<void> clear() async {
    _value = '';
  }
}
