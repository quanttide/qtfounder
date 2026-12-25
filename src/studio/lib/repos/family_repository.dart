import 'dart:convert';

import 'package:http/http.dart' as http;

import '../config.dart';
import '../models/family.dart';
import '../models/weather.dart';

/// provider 错误信封 `{"error":{"code":"...","message":"..."}}` 的 Dart 表示。
class ProviderException implements Exception {
  const ProviderException(this.code, this.message);

  final String code;
  final String message;

  @override
  String toString() => 'ProviderException($code): $message';
}

/// 家庭数据读取口：测试用假实现，生产用 [FamilyRepository]。
abstract class FamilySource {
  Future<List<Family>> fetchFamilies();

  Future<Family> createFamily(String name);

  Future<List<FamilyEvent>> fetchEvents(String familyId);

  Future<FamilyEvent> addEvent(
    String familyId,
    String text, {
    String? actor,
    String? source,
  });

  Future<Family> updateFamily(
    String familyId, {
    bool? remindDeadline,
    bool? remindLocation,
    bool? remindWeather,
  });

  Future<WeatherSnapshot> fetchWeatherToday();
}

class FamilyRepository implements FamilySource {
  FamilyRepository({required this.config, http.Client? client})
    : _client = client ?? http.Client();

  final AppConfig config;
  final http.Client _client;

  @override
  Future<List<Family>> fetchFamilies() async {
    final response = await _client.get(
      _uri('/family/families'),
      headers: _headers,
    );
    final payload = _decode(response);
    final families = payload['families'];
    if (families is! List) {
      throw const ProviderException('invalid_response', '响应缺少 families 列表');
    }
    final result = <Family>[];
    for (final item in families) {
      if (item is Map) {
        result.add(Family.fromJson(Map<String, dynamic>.from(item)));
      }
    }
    return result;
  }

  @override
  Future<List<FamilyEvent>> fetchEvents(String familyId) async {
    final response = await _client.get(
      _uri('/family/families/$familyId/events'),
      headers: _headers,
    );
    final payload = _decode(response);
    final events = payload['events'];
    if (events is! List) {
      throw const ProviderException('invalid_response', '响应缺少 events 列表');
    }
    final result = <FamilyEvent>[];
    for (final item in events) {
      if (item is Map) {
        result.add(FamilyEvent.fromJson(Map<String, dynamic>.from(item)));
      }
    }
    return result;
  }

  @override
  Future<FamilyEvent> addEvent(
    String familyId,
    String text, {
    String? actor,
    String? source,
  }) async {
    final body = <String, dynamic>{'text': text.trim()};
    final trimmedActor = actor?.trim() ?? '';
    if (trimmedActor.isNotEmpty) {
      body['actor'] = trimmedActor;
    }
    final trimmedSource = source?.trim() ?? '';
    if (trimmedSource.isNotEmpty) {
      body['source'] = trimmedSource;
    }
    final response = await _client.post(
      _uri('/family/families/$familyId/events'),
      headers: {..._headers, 'Content-Type': 'application/json'},
      body: jsonEncode(body),
    );
    final payload = _decode(response);
    return FamilyEvent.fromJson(payload);
  }

  @override
  Future<Family> updateFamily(
    String familyId, {
    bool? remindDeadline,
    bool? remindLocation,
    bool? remindWeather,
  }) async {
    final body = <String, dynamic>{};
    if (remindDeadline != null) {
      body['remindDeadline'] = remindDeadline;
    }
    if (remindLocation != null) {
      body['remindLocation'] = remindLocation;
    }
    if (remindWeather != null) {
      body['remindWeather'] = remindWeather;
    }
    final response = await _client.put(
      _uri('/family/families/$familyId'),
      headers: {..._headers, 'Content-Type': 'application/json'},
      body: jsonEncode(body),
    );
    final payload = _decode(response);
    return Family.fromJson(payload);
  }

  @override
  Future<Family> createFamily(String name) async {
    final response = await _client.post(
      _uri('/family/families'),
      headers: {..._headers, 'Content-Type': 'application/json'},
      body: jsonEncode({'name': name.trim()}),
    );
    final payload = _decode(response);
    return Family.fromJson(payload);
  }

  @override
  Future<WeatherSnapshot> fetchWeatherToday() async {
    final response = await _client.get(
      _uri('/weather/today'),
      headers: _headers,
    );
    final payload = _decode(response);
    return WeatherSnapshot.fromJson(payload);
  }

  Uri _uri(String path) => Uri.parse('${config.normalizedBaseUrl}$path');

  Map<String, String> get _headers => {
    'Authorization': 'Bearer ${config.token}',
    'Accept': 'application/json',
  };

  Map<String, dynamic> _decode(http.Response response) {
    dynamic body;
    if (response.body.isNotEmpty) {
      try {
        body = jsonDecode(response.body);
      } catch (_) {
        throw const ProviderException('invalid_response', '响应不是合法 JSON');
      }
    }
    final status = response.statusCode;
    if (status < 200 || status >= 300) {
      if (body is Map) {
        final error = body['error'];
        if (error is Map) {
          throw ProviderException(
            error['code']?.toString() ?? 'http_$status',
            error['message']?.toString() ?? '请求失败',
          );
        }
      }
      throw ProviderException('http_$status', '请求失败');
    }
    if (body is! Map) {
      throw const ProviderException('invalid_response', '响应不是 JSON 对象');
    }
    return Map<String, dynamic>.from(body);
  }
}
