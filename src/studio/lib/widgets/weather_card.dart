import 'package:flutter/material.dart';

import '../models/weather.dart';
import 'section_card.dart';

/// 「今天穿什么」卡片：首屏摘要与天气页共用。
///
/// 只渲染 provider 返回的 `weather` / `advice`；规则与文案都在 provider，不在本端算。
class WeatherCard extends StatelessWidget {
  const WeatherCard({super.key, required this.weather, required this.error});

  final WeatherSnapshot? weather;
  final String? error;

  @override
  Widget build(BuildContext context) {
    final snapshot = weather;
    if (snapshot == null) {
      return SectionCard(
        title: '今天穿什么',
        child: Text(error == null ? '正在获取天气…' : '天气暂不可用：$error'),
      );
    }
    final daily = snapshot.weather;
    final advice = snapshot.advice;
    return SectionCard(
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
