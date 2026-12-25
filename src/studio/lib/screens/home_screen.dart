import 'package:flutter/material.dart';

import '../models/family.dart';
import '../models/weather.dart';
import '../repos/family_repository.dart';

/// alpha.2：首屏家庭记忆——家人、东西放在哪、快递与动态；可追加一条事件。
class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.source, this.onSignOut});

  final FamilySource source;

  /// 退出登录：清掉本机令牌并回到登录页。
  final VoidCallback? onSignOut;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  final _textController = TextEditingController();
  final _actorController = TextEditingController();

  bool _loading = true;
  bool _sending = false;
  Object? _error;
  List<Family> _families = const [];
  Family? _family;
  List<FamilyEvent> _events = const [];
  WeatherSnapshot? _weather;
  String? _weatherError;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _textController.dispose();
    _actorController.dispose();
    super.dispose();
  }

  Future<void> _load({String? familyId}) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final families = await widget.source.fetchFamilies();
      Family? family;
      if (families.isNotEmpty) {
        family = families.firstWhere(
          (item) => item.id == familyId,
          orElse: () => families.first,
        );
      }
      final events = family == null
          ? const <FamilyEvent>[]
          : await widget.source.fetchEvents(family.id);
      WeatherSnapshot? weather;
      String? weatherError;
      try {
        weather = await widget.source.fetchWeatherToday();
      } catch (error) {
        weatherError = _describeError(error);
      }
      if (!mounted) {
        return;
      }
      setState(() {
        _families = families;
        _family = family;
        _events = events;
        _weather = weather;
        _weatherError = weatherError;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _error = error;
        _loading = false;
      });
    }
  }

  Future<void> _createFamily() async {
    final name = await showDialog<String>(
      context: context,
      builder: (_) => const _CreateFamilyDialog(),
    );
    final trimmed = name?.trim() ?? '';
    if (trimmed.isEmpty || !mounted) {
      return;
    }
    try {
      final created = await widget.source.createFamily(trimmed);
      if (!mounted) {
        return;
      }
      await _load(familyId: created.id);
    } catch (error) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('新建家庭失败：${_describeError(error)}')),
      );
    }
  }

  Future<void> _submitEvent() async {
    final family = _family;
    final text = _textController.text.trim();
    if (family == null || text.isEmpty || _sending) {
      return;
    }
    final actor = _actorController.text.trim();
    setState(() => _sending = true);
    try {
      final created = await widget.source.addEvent(
        family.id,
        text,
        actor: actor.isEmpty ? null : actor,
      );
      if (!mounted) {
        return;
      }
      _textController.clear();
      _actorController.clear();
      setState(() {
        _events = [..._events, created];
        _sending = false;
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _sending = false);
      final message = error is ProviderException
          ? error.message
          : error.toString();
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('写入失败：$message')));
    }
  }

  Future<void> _toggleReminder({
    bool? deadline,
    bool? location,
    bool? weather,
  }) async {
    final family = _family;
    if (family == null) {
      return;
    }
    try {
      final updated = await widget.source.updateFamily(
        family.id,
        remindDeadline: deadline,
        remindLocation: location,
        remindWeather: weather,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _family = updated;
        _families = [
          for (final item in _families) item.id == updated.id ? updated : item,
        ];
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('更新提醒失败：${_describeError(error)}')),
      );
    }
  }

  String _describeError(Object error) => error is ProviderException
      ? '${error.message}（${error.code}）'
      : error.toString();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('家庭记忆'),
        actions: [
          if (widget.onSignOut != null)
            IconButton(
              onPressed: widget.onSignOut,
              icon: const Icon(Icons.logout),
              tooltip: '退出登录',
            ),
          IconButton(
            onPressed: _loading ? null : () => _load(familyId: _family?.id),
            icon: const Icon(Icons.refresh),
            tooltip: '刷新',
          ),
        ],
      ),
      body: _buildBody(context),
    );
  }

  Widget _buildBody(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    final error = _error;
    if (error != null) {
      final needsToken =
          error is ProviderException && error.code == 'authorization_required';
      return _ErrorView(
        error: error,
        onRetry: () => _load(familyId: _family?.id),
        onSignOut: needsToken ? widget.onSignOut : null,
      );
    }
    final family = _family;
    if (_families.isEmpty || family == null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Text('还没有家庭'),
              const SizedBox(height: 8),
              const Text('新建一个家庭，把家人、东西放在哪和快递动态记在一起'),
              const SizedBox(height: 16),
              FilledButton(onPressed: _createFamily, child: const Text('新建家庭')),
            ],
          ),
        ),
      );
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (_families.length > 1)
          _FamilyPicker(
            families: _families,
            selected: family,
            onChanged: (id) => _load(familyId: id),
          ),
        Text(family.name, style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 12),
        _WeatherCard(weather: _weather, error: _weatherError),
        const SizedBox(height: 12),
        _SectionCard(
          title: '家人',
          child: family.members.isEmpty
              ? const Text('还没有成员')
              : Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    for (final member in family.members)
                      Chip(label: Text(member)),
                  ],
                ),
        ),
        const SizedBox(height: 12),
        _SectionCard(
          title: '提醒',
          child: Column(
            children: [
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('取件时限提醒'),
                value: family.remindDeadline,
                onChanged: (value) => _toggleReminder(deadline: value),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('存放位置提醒'),
                value: family.remindLocation,
                onChanged: (value) => _toggleReminder(location: value),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('天气穿衣提醒'),
                value: family.remindWeather,
                onChanged: (value) => _toggleReminder(weather: value),
              ),
            ],
          ),
        ),
        const SizedBox(height: 12),
        _SectionCard(
          title: '东西放在哪',
          child: _PlacesView(family: family),
        ),
        const SizedBox(height: 12),
        _SectionCard(
          title: '快递与动态',
          child: _EventsView(events: _events),
        ),
        const SizedBox(height: 12),
        _SectionCard(
          title: '记一条',
          child: Column(
            children: [
              TextField(
                controller: _actorController,
                decoration: const InputDecoration(
                  labelText: '谁（可选）',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 8),
              TextField(
                controller: _textController,
                minLines: 1,
                maxLines: 3,
                decoration: const InputDecoration(
                  labelText: '一句话记下来',
                  hintText: '快递到了 / 钥匙放在鞋柜',
                  border: OutlineInputBorder(),
                ),
                onSubmitted: (_) => _submitEvent(),
              ),
              const SizedBox(height: 8),
              Align(
                alignment: Alignment.centerRight,
                child: FilledButton(
                  onPressed: _sending ? null : _submitEvent,
                  child: Text(_sending ? '写入中…' : '记一条'),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _CreateFamilyDialog extends StatefulWidget {
  const _CreateFamilyDialog();

  @override
  State<_CreateFamilyDialog> createState() => _CreateFamilyDialogState();
}

class _CreateFamilyDialogState extends State<_CreateFamilyDialog> {
  final _controller = TextEditingController();

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _submit() {
    final name = _controller.text.trim();
    if (name.isEmpty) {
      return;
    }
    Navigator.of(context).pop(name);
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('新建家庭'),
      content: TextField(
        controller: _controller,
        autofocus: true,
        decoration: const InputDecoration(
          labelText: '家庭名',
          hintText: '咱们仨',
          border: OutlineInputBorder(),
        ),
        onSubmitted: (_) => _submit(),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(onPressed: _submit, child: const Text('创建')),
      ],
    );
  }
}

class _FamilyPicker extends StatelessWidget {
  const _FamilyPicker({
    required this.families,
    required this.selected,
    required this.onChanged,
  });

  final List<Family> families;
  final Family selected;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Row(
        children: [
          const Text('切换家庭：'),
          DropdownButton<String>(
            value: selected.id,
            items: [
              for (final family in families)
                DropdownMenuItem(value: family.id, child: Text(family.name)),
            ],
            onChanged: (id) {
              if (id != null) {
                onChanged(id);
              }
            },
          ),
        ],
      ),
    );
  }
}

class _WeatherCard extends StatelessWidget {
  const _WeatherCard({required this.weather, required this.error});

  final WeatherSnapshot? weather;
  final String? error;

  @override
  Widget build(BuildContext context) {
    final snapshot = weather;
    if (snapshot == null) {
      return _SectionCard(
        title: '今天穿什么',
        child: Text(error == null ? '正在获取天气…' : '天气暂不可用：$error'),
      );
    }
    final daily = snapshot.weather;
    final advice = snapshot.advice;
    return _SectionCard(
      title: '今天穿什么${snapshot.stale ? '（旧数据）' : ''}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '${snapshot.date} · ${snapshot.location} · ${daily.description} ${daily.tempMin.toStringAsFixed(0)}~${daily.tempMax.toStringAsFixed(0)}°C',
          ),
          const SizedBox(height: 4),
          Text('等级：${advice.level}；${advice.items.join('、')}'),
          const SizedBox(height: 4),
          Text(advice.text),
          const SizedBox(height: 4),
          Text('依据：${advice.reason}'),
        ],
      ),
    );
  }
}

class _SectionCard extends StatelessWidget {
  const _SectionCard({required this.title, required this.child});

  final String title;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            child,
          ],
        ),
      ),
    );
  }
}

class _PlacesView extends StatelessWidget {
  const _PlacesView({required this.family});

  final Family family;

  @override
  Widget build(BuildContext context) {
    final rooms = family.rooms.isEmpty ? '还没有收纳房间' : family.rooms.join('、');
    final locations = family.locations.isEmpty
        ? '还没有可取件后放的区域'
        : family.locations.join('、');
    final rules = family.areaRules.entries
        .map((entry) => '${entry.key} → ${entry.value}')
        .join('；');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('收纳房间：$rooms'),
        const SizedBox(height: 4),
        Text('驿站取回后放：$locations'),
        if (rules.isNotEmpty) ...[
          const SizedBox(height: 4),
          Text('驿站规则：$rules'),
        ],
      ],
    );
  }
}

class _EventsView extends StatelessWidget {
  const _EventsView({required this.events});

  final List<FamilyEvent> events;

  @override
  Widget build(BuildContext context) {
    if (events.isEmpty) {
      return const Text('还没有动态');
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final event in events)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Text(
              '${event.time}${event.actor == null || event.actor!.isEmpty ? '' : ' · ${event.actor}'}：${event.text}',
            ),
          ),
      ],
    );
  }
}

class _ErrorView extends StatelessWidget {
  const _ErrorView({
    required this.error,
    required this.onRetry,
    this.onSignOut,
  });

  final Object error;
  final VoidCallback onRetry;
  final VoidCallback? onSignOut;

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
            if (onSignOut != null) ...[
              const SizedBox(height: 8),
              OutlinedButton(onPressed: onSignOut, child: const Text('重新登录')),
            ],
          ],
        ),
      ),
    );
  }
}
