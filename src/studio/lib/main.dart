import 'package:flutter/material.dart';

import 'config.dart';
import 'repos/auth_repository.dart';
import 'repos/family_repository.dart';
import 'screens/login_screen.dart';
import 'screens/workspace_shell.dart';
import 'token_store.dart';

void main() {
  runApp(
    StudioApp(
      config: AppConfig.fromEnvironment(),
      tokenStore: PrefsTokenStore(),
    ),
  );
}

/// studio 入口：连 provider 的家庭记忆。
///
/// 账号体系：走身份云 qtcloud-auth 的 OAuth 密码模式登录换 access_token，
/// 令牌只存本机（Web 端 localStorage）；未登录先展示登录页。
/// `--dart-define=QTFOUNDER_API_TOKEN` 有值时直接作为默认令牌（本地联调用）。
class StudioApp extends StatefulWidget {
  const StudioApp({
    super.key,
    required this.config,
    this.source,
    this.tokenStore,
    this.auth,
  });

  final AppConfig config;
  final FamilySource? source;
  final TokenStore? tokenStore;
  final AuthRepository? auth;

  @override
  State<StudioApp> createState() => _StudioAppState();
}

class _StudioAppState extends State<StudioApp> {
  late final TokenStore _tokenStore = widget.tokenStore ?? PrefsTokenStore();
  late final AuthRepository _auth =
      widget.auth ?? AuthRepository(config: widget.config, store: _tokenStore);

  bool _loading = true;
  String _token = '';

  @override
  void initState() {
    super.initState();
    if (widget.config.hasToken) {
      _token = widget.config.token;
      _loading = false;
    } else {
      _loadStoredToken();
    }
  }

  Future<void> _loadStoredToken() async {
    String stored;
    try {
      stored = await _auth.token();
    } catch (_) {
      stored = '';
    }
    if (!mounted) {
      return;
    }
    setState(() {
      _token = stored;
      _loading = false;
    });
  }

  void _onLoggedIn(String token) {
    if (!mounted) {
      return;
    }
    setState(() => _token = token);
  }

  Future<void> _signOut() async {
    try {
      await _auth.logout();
    } catch (_) {
      // 清本机存储失败不阻塞回到登录页
    }
    if (!mounted) {
      return;
    }
    setState(() => _token = '');
  }

  @override
  Widget build(BuildContext context) {
    final config = widget.config.withToken(_token);
    final familySource = widget.source ?? FamilyRepository(config: config);
    return MaterialApp(
      title: '量潮创始人 Studio',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFF4F46E5),
          surface: Colors.white,
          brightness: Brightness.light,
        ),
        scaffoldBackgroundColor: const Color(0xFFF1F5F9),
        useMaterial3: true,
      ),
      home: _buildHome(config, familySource),
    );
  }

  Widget _buildHome(AppConfig config, FamilySource familySource) {
    if (_loading) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }
    if (!config.hasToken) {
      return LoginScreen(auth: _auth, onLoggedIn: _onLoggedIn);
    }
    return WorkspaceShell(source: familySource, onSignOut: _signOut);
  }
}
