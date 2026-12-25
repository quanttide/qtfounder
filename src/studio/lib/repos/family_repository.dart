import 'dart:convert';

import 'package:http/http.dart' as http;

import '../config.dart';
import '../models/family.dart';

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

  Future<List<FamilyEvent>> fetchEvents(String familyId);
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
