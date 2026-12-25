/// 运行期配置：provider 与身份云（qtcloud-auth）的基址可由 --dart-define 覆盖；
/// 令牌来自账号登录并存本机，`--dart-define=QTFOUNDER_API_TOKEN` 可作默认令牌。
class AppConfig {
  const AppConfig({
    required this.baseUrl,
    required this.token,
    this.authBaseUrl = defaultAuthBaseUrl,
  });

  /// 线上 FC 触发器地址；本地联调用 --dart-define=QTFOUNDER_API_BASE_URL=... 覆盖。
  static const String defaultBaseUrl =
      'https://qtfounder-prod-hwqnwikxtn.cn-hangzhou.fcapp.run';

  /// 身份云 qtcloud-auth 基址：登录换令牌走 `/oauth/token`。
  static const String defaultAuthBaseUrl =
      'https://api.quanttide.com/qtcloud-auth';

  factory AppConfig.fromEnvironment() => const AppConfig(
    baseUrl: String.fromEnvironment(
      'QTFOUNDER_API_BASE_URL',
      defaultValue: defaultBaseUrl,
    ),
    authBaseUrl: String.fromEnvironment(
      'QTFOUNDER_AUTH_API_URL',
      defaultValue: defaultAuthBaseUrl,
    ),
    token: String.fromEnvironment('QTFOUNDER_API_TOKEN'),
  );

  final String baseUrl;
  final String authBaseUrl;
  final String token;

  bool get hasToken => token.isNotEmpty;

  /// 只替换令牌，基址不变。
  AppConfig withToken(String token) =>
      AppConfig(baseUrl: baseUrl, authBaseUrl: authBaseUrl, token: token);

  /// 去掉结尾斜杠，拼路径时统一由调用方加 `/...`。
  String get normalizedBaseUrl => _trimTrailingSlash(baseUrl);

  String get normalizedAuthBaseUrl => _trimTrailingSlash(authBaseUrl);

  static String _trimTrailingSlash(String url) {
    var value = url.trim();
    while (value.endsWith('/')) {
      value = value.substring(0, value.length - 1);
    }
    return value;
  }
}
