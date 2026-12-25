import 'package:flutter/material.dart';

import '../models/family.dart';
import '../repos/family_repository.dart';

/// alpha.1：连上 provider 后列出家庭；错误按 provider 统一错误体展示。
class FamilyListScreen extends StatefulWidget {
  const FamilyListScreen({super.key, required this.source});

  final FamilySource source;

  @override
  State<FamilyListScreen> createState() => _FamilyListScreenState();
}

class _FamilyListScreenState extends State<FamilyListScreen> {
  late Future<List<Family>> _families;

  @override
  void initState() {
    super.initState();
    _families = widget.source.fetchFamilies();
  }

  void _reload() {
    setState(() {
      _families = widget.source.fetchFamilies();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('家庭记忆'),
        actions: [
          IconButton(
            onPressed: _reload,
            icon: const Icon(Icons.refresh),
            tooltip: '刷新',
          ),
        ],
      ),
      body: FutureBuilder<List<Family>>(
        future: _families,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const Center(child: CircularProgressIndicator());
          }
          if (snapshot.hasError) {
            return _ErrorView(error: snapshot.error!, onRetry: _reload);
          }
          final families = snapshot.data ?? const <Family>[];
          if (families.isEmpty) {
            return const Center(child: Text('还没有家庭，等 provider 里有家庭档案再来看'));
          }
          return ListView.separated(
            padding: const EdgeInsets.all(16),
            itemCount: families.length,
            separatorBuilder: (context, index) => const SizedBox(height: 12),
            itemBuilder: (context, index) =>
                _FamilyCard(family: families[index]),
          );
        },
      ),
    );
  }
}

class _FamilyCard extends StatelessWidget {
  const _FamilyCard({required this.family});

  final Family family;

  @override
  Widget build(BuildContext context) {
    final members = family.members.isEmpty ? '还没有成员' : family.members.join('、');
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(family.name, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            Text('成员：$members'),
            const SizedBox(height: 4),
            Text(
              '收纳区域 ${family.rooms.length} 个 · 可放区域 ${family.locations.length} 个',
            ),
            const SizedBox(height: 4),
            Text(
              '提醒：取件时限 ${_onOff(family.remindDeadline)} · 存放位置 ${_onOff(family.remindLocation)} · 天气穿衣 ${_onOff(family.remindWeather)}',
            ),
          ],
        ),
      ),
    );
  }

  static String _onOff(bool value) => value ? '开' : '关';
}

class _ErrorView extends StatelessWidget {
  const _ErrorView({required this.error, required this.onRetry});

  final Object error;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final providerError = error is ProviderException
        ? error as ProviderException
        : null;
    final message = providerError?.message ?? error.toString();
    final code = providerError?.code;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text('连不上 provider'),
            const SizedBox(height: 8),
            Text(
              code == null ? message : '$message（$code）',
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 16),
            FilledButton(onPressed: onRetry, child: const Text('重试')),
          ],
        ),
      ),
    );
  }
}
