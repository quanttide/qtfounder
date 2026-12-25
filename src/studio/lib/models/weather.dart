/// 当日天气指标：字段与 provider `GET /weather/today` 的 `weather` 对齐。
class WeatherDaily {
  const WeatherDaily({
    required this.tempMin,
    required this.tempMax,
    required this.precipitationProbability,
    required this.windSpeedMax,
    required this.uvIndexMax,
    required this.weatherCode,
    required this.description,
  });

  factory WeatherDaily.fromJson(Map<String, dynamic> json) {
    return WeatherDaily(
      tempMin: _double(json['tempMin']),
      tempMax: _double(json['tempMax']),
      precipitationProbability: _double(json['precipitationProbability']),
      windSpeedMax: _double(json['windSpeedMax']),
      uvIndexMax: _double(json['uvIndexMax']),
      weatherCode: _int(json['weatherCode']),
      description: json['description']?.toString() ?? '',
    );
  }

  final double tempMin;
  final double tempMax;
  final double precipitationProbability;
  final double windSpeedMax;
  final double uvIndexMax;
  final int weatherCode;
  final String description;
}

/// 穿衣建议：provider 规则算出的分级、事项、依据与模板文案。
class WeatherAdvice {
  const WeatherAdvice({
    required this.level,
    required this.items,
    required this.reason,
    required this.text,
  });

  factory WeatherAdvice.fromJson(Map<String, dynamic> json) {
    final items = json['items'];
    return WeatherAdvice(
      level: json['level']?.toString() ?? '',
      items: items is List
          ? items.map((item) => item.toString()).toList(growable: false)
          : const [],
      reason: json['reason']?.toString() ?? '',
      text: json['text']?.toString() ?? '',
    );
  }

  final String level;
  final List<String> items;
  final String reason;
  final String text;
}

/// 当日天气快照：provider 返回的 date / location / weather / advice / stale / fetchedAt。
class WeatherSnapshot {
  const WeatherSnapshot({
    required this.date,
    required this.location,
    required this.weather,
    required this.advice,
    required this.stale,
    required this.fetchedAt,
  });

  factory WeatherSnapshot.fromJson(Map<String, dynamic> json) {
    final weather = json['weather'];
    final advice = json['advice'];
    return WeatherSnapshot(
      date: json['date']?.toString() ?? '',
      location: json['location']?.toString() ?? '',
      weather: weather is Map
          ? WeatherDaily.fromJson(Map<String, dynamic>.from(weather))
          : const WeatherDaily(
              tempMin: 0,
              tempMax: 0,
              precipitationProbability: 0,
              windSpeedMax: 0,
              uvIndexMax: 0,
              weatherCode: 0,
              description: '',
            ),
      advice: advice is Map
          ? WeatherAdvice.fromJson(Map<String, dynamic>.from(advice))
          : const WeatherAdvice(level: '', items: [], reason: '', text: ''),
      stale: json['stale'] == true,
      fetchedAt: json['fetchedAt']?.toString() ?? '',
    );
  }

  final String date;
  final String location;
  final WeatherDaily weather;
  final WeatherAdvice advice;
  final bool stale;
  final String fetchedAt;
}

double _double(Object? value) => value is num ? value.toDouble() : 0;

int _int(Object? value) => value is num ? value.toInt() : 0;
