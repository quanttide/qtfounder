import 'package:flutter/material.dart';

import '../repos/family_repository.dart';
import 'home_screen.dart';
import 'weather_screen.dart';

/// 工作台外壳：固定侧边栏 + 弹性内容区（照 qtclass studio 的 WorkspaceShell 惯例）。
///
/// 侧栏分组「家庭」：家庭记忆 / 今天穿什么；底部是当前账号的退出登录入口。
/// 一级导航保持选中，详情经各页内部交互进入（弹窗 / 刷新）。
class WorkspaceShell extends StatefulWidget {
  const WorkspaceShell({super.key, required this.source, this.onSignOut});

  final FamilySource source;
  final VoidCallback? onSignOut;

  @override
  State<WorkspaceShell> createState() => _WorkspaceShellState();
}

class _WorkspaceShellState extends State<WorkspaceShell> {
  int _index = 0;

  static const _labels = ['家庭记忆', '今天穿什么'];
  static const _icons = [Icons.home_outlined, Icons.wb_sunny_outlined];

  void _go(int index) => setState(() => _index = index);

  @override
  Widget build(BuildContext context) {
    final pages = [
      HomeScreen(source: widget.source, onSignOut: widget.onSignOut),
      WeatherScreen(source: widget.source),
    ];
    return Scaffold(
      body: LayoutBuilder(
        builder: (context, constraints) {
          final compact = constraints.maxWidth < 720;
          return Row(
            children: [
              _Sidebar(
                compact: compact,
                selectedIndex: _index,
                labels: _labels,
                icons: _icons,
                onSelect: _go,
                onSignOut: widget.onSignOut,
              ),
              Expanded(
                child: IndexedStack(index: _index, children: pages),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _Sidebar extends StatelessWidget {
  const _Sidebar({
    required this.compact,
    required this.selectedIndex,
    required this.labels,
    required this.icons,
    required this.onSelect,
    this.onSignOut,
  });

  final bool compact;
  final int selectedIndex;
  final List<String> labels;
  final List<IconData> icons;
  final ValueChanged<int> onSelect;
  final VoidCallback? onSignOut;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final scheme = theme.colorScheme;
    return Container(
      width: compact ? 76 : 220,
      decoration: BoxDecoration(
        color: scheme.surface,
        border: Border(right: BorderSide(color: scheme.outlineVariant)),
      ),
      child: SafeArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: EdgeInsets.fromLTRB(compact ? 8 : 16, 18, 8, 12),
              child: Text(
                compact ? 'Studio' : '量潮创始人 Studio',
                textAlign: compact ? TextAlign.center : TextAlign.left,
                style: theme.textTheme.titleSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            Expanded(
              child: ListView(
                padding: EdgeInsets.symmetric(horizontal: compact ? 4 : 8),
                children: [
                  if (!compact)
                    Padding(
                      padding: const EdgeInsets.fromLTRB(8, 8, 8, 4),
                      child: Text(
                        '家庭',
                        style: theme.textTheme.labelSmall?.copyWith(
                          color: scheme.onSurfaceVariant,
                        ),
                      ),
                    ),
                  for (var i = 0; i < labels.length; i++) _navItem(context, i),
                ],
              ),
            ),
            if (onSignOut != null) ...[
              const Divider(height: 1),
              Padding(
                padding: EdgeInsets.symmetric(
                  horizontal: compact ? 4 : 8,
                  vertical: 8,
                ),
                child: Align(
                  alignment: compact ? Alignment.center : Alignment.centerLeft,
                  child: _signOutButton(scheme),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _navItem(BuildContext context, int index) {
    final scheme = Theme.of(context).colorScheme;
    final selected = selectedIndex == index;
    final color = selected ? scheme.primary : scheme.onSurfaceVariant;
    final decoration = BoxDecoration(
      color: selected
          ? scheme.primary.withValues(alpha: 0.10)
          : Colors.transparent,
      borderRadius: BorderRadius.circular(8),
    );
    if (compact) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 2),
        child: InkWell(
          onTap: () => onSelect(index),
          borderRadius: BorderRadius.circular(8),
          child: Container(
            padding: const EdgeInsets.symmetric(vertical: 8),
            decoration: decoration,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(icons[index], size: 20, color: color),
                const SizedBox(height: 4),
                Text(
                  labels[index],
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                    color: color,
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: InkWell(
        onTap: () => onSelect(index),
        borderRadius: BorderRadius.circular(8),
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 10),
          decoration: decoration,
          child: Row(
            children: [
              Icon(icons[index], size: 20, color: color),
              const SizedBox(width: 10),
              Text(
                labels[index],
                style: TextStyle(
                  fontSize: 14,
                  fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                  color: color,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _signOutButton(ColorScheme scheme) {
    if (compact) {
      return Tooltip(
        message: '退出登录',
        child: TextButton(
          onPressed: onSignOut,
          style: TextButton.styleFrom(
            foregroundColor: scheme.onSurfaceVariant,
            padding: EdgeInsets.zero,
            minimumSize: const Size(64, 36),
            tapTargetSize: MaterialTapTargetSize.shrinkWrap,
          ),
          child: const Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(Icons.logout, size: 18),
              Text('退出', style: TextStyle(fontSize: 11)),
            ],
          ),
        ),
      );
    }
    return TextButton.icon(
      onPressed: onSignOut,
      style: TextButton.styleFrom(
        foregroundColor: scheme.onSurfaceVariant,
        visualDensity: VisualDensity.compact,
        padding: const EdgeInsets.symmetric(horizontal: 8),
      ),
      icon: const Icon(Icons.logout, size: 16),
      label: const Text('退出登录', style: TextStyle(fontSize: 12)),
    );
  }
}
