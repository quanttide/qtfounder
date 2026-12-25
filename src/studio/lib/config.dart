/// 运行期配置：线上 provider 地址由 --dart-define 注入，令牌可在运行时由用户粘贴。
class AppConfig {
  const AppConfig({required this.baseUrl, required this.token});

  /// 线上 FC 触发器地址；本地联调用 --dart-define=QTFOUNDER_API_BASE_URL=... 覆盖。
  static const String defaultBaseUrl =
      'https://qtfounder-prod-hwqnwikxtn.cn-hangzhou.fcapp.run';

  factory AppConfig.fromEnvironment() => const AppConfig(
    baseUrl: String.fromEnvironment(
      'QTFOUNDER_API_BASE_URL',
      defaultValue: defaultBaseUrl,
    ),
    token: String.fromEnvironment('QTFOUNDER_API_TOKEN'),
  );

  final String baseUrl;
  final String token;

  bool get hasToken => token.isNotEmpty;

  /// 只替换令牌，基址不变。
  AppConfig withToken(String token) =>
      AppConfig(baseUrl: baseUrl, token: token);

  /// 去掉结尾斜杠，拼路径时统一由调用方加 `/...`。
  String get normalizedBaseUrl {
    var url = baseUrl.trim();
    while (url.endsWith('/')) {
      url = url.substring(0, url.length - 1);
    }
    return url;
  }
}
