import 'package:flutter/material.dart';

void main() {
  runApp(const StudioApp());
}

/// studio 桌面端入口。
///
/// 原 `lib/asset`（资产抽查）、`lib/data`（标注规则）、`lib/meta`（契约元数据）
/// 三块按 fiction/memory 旧架构建的职能已整体清空；qtfounder 定位收敛为
/// 「家庭记忆」（记住家里东西放在哪、快递到没到，家人共用），本端位待按新定位
/// 重设，暂只保留一个说明现状的页面。
class StudioApp extends StatelessWidget {
  const StudioApp({super.key});

  @override
  Widget build(BuildContext context) {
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
      home: const StudioStatusPage(),
    );
  }
}

/// 端位现状页：不描述任何未定的界面。
class StudioStatusPage extends StatelessWidget {
  const StudioStatusPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const Scaffold(
      body: Center(
        child: Padding(
          padding: EdgeInsets.all(32),
          child: Text('家庭记忆的桌面端尚未重设', textAlign: TextAlign.center),
        ),
      ),
    );
  }
}
