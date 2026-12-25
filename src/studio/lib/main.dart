import 'package:flutter/material.dart';

import 'config.dart';
import 'repos/family_repository.dart';
import 'screens/family_list_screen.dart';

void main() {
  runApp(StudioApp(config: AppConfig.fromEnvironment()));
}

/// studio 桌面端入口：连 provider 的家庭记忆。
class StudioApp extends StatelessWidget {
  const StudioApp({super.key, required this.config, this.source});

  final AppConfig config;
  final FamilySource? source;

  @override
  Widget build(BuildContext context) {
    final familySource = source ?? FamilyRepository(config: config);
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
      home: config.hasToken
          ? FamilyListScreen(source: familySource)
          : const _MissingTokenPage(),
    );
  }
}

class _MissingTokenPage extends StatelessWidget {
  const _MissingTokenPage();

  @override
  Widget build(BuildContext context) {
    return const Scaffold(
      body: Center(
        child: Padding(
          padding: EdgeInsets.all(32),
          child: Text(
            '家庭记忆桌面端需要身份令牌：\n'
            '运行时通过 --dart-define=QTFOUNDER_API_TOKEN=<个人访问令牌> 提供，\n'
            'provider 地址用 --dart-define=QTFOUNDER_API_BASE_URL=... 覆盖。',
            textAlign: TextAlign.center,
          ),
        ),
      ),
    );
  }
}
