import 'package:flutter/material.dart';

import '../models/weather.dart';
import '../repos/family_repository.dart';
import '../widgets/weather_card.dart';

/// 今天穿什么：展示 provider 当日天气与穿衣建议（规则与模板文案都在 provider）。
class WeatherScreen extends StatefulWidget {
  const WeatherScreen({super.key, required this.source});

  final FamilySource source;

  @override
  State<WeatherScreen> createState() => _WeatherScreenState();
}

class _WeatherScreenState extends State<WeatherScreen> {
  bool _loading = true;
  WeatherSnapshot? _weather;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final weather = await widget.source.fetchWeatherToday();
      if (!mounted) {
        return;
      }
      setState(() {
        _weather = weather;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _weather = null;
        _error = _describeError(error);
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('今天穿什么'),
        actions: [
          IconButton(
            onPressed: _loading ? null : _load,
            icon: const Icon(Icons.refresh),
            tooltip: '刷新',
          ),
        ],
      ),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [WeatherCard(weather: _weather, error: _error)],
    );
  }
}

String _describeError(Object error) => error is ProviderException
    ? '${error.message}（${error.code}）'
    : error.toString();
