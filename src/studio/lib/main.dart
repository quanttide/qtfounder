import 'package:flutter/material.dart';

import 'config.dart';
import 'repos/family_repository.dart';
import 'screens/home_screen.dart';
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
/// 令牌来源：`--dart-define=QTFOUNDER_API_TOKEN` 有值则直接用；否则读本机存储；
/// 都没有时展示粘贴令牌页，令牌只留在本机浏览器，不随构建产物下发。
class StudioApp extends StatefulWidget {
  const StudioApp({
    super.key,
    required this.config,
    this.source,
    this.tokenStore,
  });

  final AppConfig config;
  final FamilySource? source;
  final TokenStore? tokenStore;

  @override
  State<StudioApp> createState() => _StudioAppState();
}

class _StudioAppState extends State<StudioApp> {
  late final TokenStore _tokenStore = widget.tokenStore ?? PrefsTokenStore();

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
      stored = await _tokenStore.read();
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

  Future<void> _submitToken(String token) async {
    final trimmed = token.trim();
    if (trimmed.isEmpty) {
      return;
    }
    await _tokenStore.write(trimmed);
    if (!mounted) {
      return;
    }
    setState(() => _token = trimmed);
  }

  Future<void> _signOut() async {
    try {
      await _tokenStore.clear();
    } catch (_) {
      // 清本机存储失败不阻塞回到粘贴页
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
      return TokenPage(onSubmit: _submitToken);
    }
    return HomeScreen(source: familySource, onSignOut: _signOut);
  }
}

/// 粘贴个人访问令牌页：令牌只存在本机。
class TokenPage extends StatefulWidget {
  const TokenPage({super.key, required this.onSubmit});

  final Future<void> Function(String token) onSubmit;

  @override
  State<TokenPage> createState() => _TokenPageState();
}

class _TokenPageState extends State<TokenPage> {
  final _controller = TextEditingController();
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final token = _controller.text.trim();
    if (token.isEmpty || _submitting) {
      return;
    }
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.onSubmit(token);
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _submitting = false;
        _error = '保存令牌失败：$error';
      });
      return;
    }
    if (mounted) {
      setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final error = _error;
    return Scaffold(
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 420),
          child: Padding(
            padding: const EdgeInsets.all(32),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  '家庭记忆需要身份令牌',
                  style: Theme.of(context).textTheme.titleMedium,
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 8),
                const Text(
                  '粘贴你的个人访问令牌，只保存在本机浏览器，不随页面下发。',
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 16),
                TextField(
                  controller: _controller,
                  obscureText: true,
                  decoration: const InputDecoration(
                    labelText: '个人访问令牌',
                    border: OutlineInputBorder(),
                  ),
                  onSubmitted: (_) => _submit(),
                ),
                const SizedBox(height: 12),
                FilledButton(
                  onPressed: _submitting ? null : _submit,
                  child: Text(_submitting ? '进入中…' : '进入'),
                ),
                if (error != null) ...[
                  const SizedBox(height: 12),
                  Text(error, textAlign: TextAlign.center),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}
