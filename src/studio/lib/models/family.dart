/// 家庭档案：字段与 provider `/family` 一一对齐。
class Family {
  const Family({
    required this.id,
    required this.name,
    required this.members,
    required this.locations,
    required this.rooms,
    required this.areaRules,
    required this.remindDeadline,
    required this.remindLocation,
    required this.remindWeather,
  });

  factory Family.fromJson(Map<String, dynamic> json) {
    return Family(
      id: json['id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      members: _stringList(json['members']),
      locations: _stringList(json['locations']),
      rooms: _stringList(json['rooms']),
      areaRules: _stringMap(json['areaRules']),
      remindDeadline: json['remindDeadline'] == true,
      remindLocation: json['remindLocation'] == true,
      remindWeather: json['remindWeather'] == true,
    );
  }

  final String id;
  final String name;
  final List<String> members;
  final List<String> locations;
  final List<String> rooms;
  final Map<String, String> areaRules;
  final bool remindDeadline;
  final bool remindLocation;
  final bool remindWeather;
}

/// 家庭时间线上的一条事件（provider 用 `t` 存时间）。
class FamilyEvent {
  const FamilyEvent({
    required this.time,
    this.actor,
    required this.text,
    this.source,
  });

  factory FamilyEvent.fromJson(Map<String, dynamic> json) {
    return FamilyEvent(
      time: json['t']?.toString() ?? '',
      actor: json['actor']?.toString(),
      text: json['text']?.toString() ?? '',
      source: json['source']?.toString(),
    );
  }

  final String time;
  final String? actor;
  final String text;
  final String? source;
}

List<String> _stringList(Object? value) {
  if (value is! List) {
    return const [];
  }
  return value.map((item) => item.toString()).toList(growable: false);
}

Map<String, String> _stringMap(Object? value) {
  if (value is! Map) {
    return const {};
  }
  return value.map((key, item) => MapEntry(key.toString(), item.toString()));
}
