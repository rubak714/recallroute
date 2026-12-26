import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

/// An error with a message that a student can read.
class ApiError implements Exception {
  ApiError(this.message);
  final String message;
  @override
  String toString() => message;
}

class Note {
  Note.fromJson(Map<String, dynamic> j)
    : id = j['id'] as int,
      title = j['title'] as String,
      body = j['body'] as String,
      cards = j['cards'] as int,
      due = j['due'] as int;
  final int id;
  final String title;
  final String body;
  final int cards;
  final int due;
}

class StudyCard {
  StudyCard.fromJson(Map<String, dynamic> j)
    : id = j['id'] as int,
      question = j['question'] as String,
      answer = j['answer'] as String,
      wrong = (j['wrong'] as List).cast<String>(),
      quote = j['quote'] as String,
      next = (j['next'] as Map<String, dynamic>? ?? {}).map(
        (rating, seconds) => MapEntry(rating, Duration(seconds: seconds as int)),
      );
  final int id;
  final String question;
  final String answer;
  final List<String> wrong;
  final String quote;

  /// How long each rating sends the card away. Only filled for due cards.
  final Map<String, Duration> next;
}

class Attempt {
  Attempt.fromJson(Map<String, dynamic> j)
    : model = j['model'] as String,
      tier = j['tier'] as int,
      outcome = j['outcome'] as String,
      reason = j['reason'] as String? ?? '',
      latency = Duration(milliseconds: j['latency_ms'] as int),
      cost = (j['cost_usd'] as num).toDouble();
  final String model;
  final int tier;
  final String outcome;
  final String reason;
  final Duration latency;
  final double cost;
}

/// Which models worked on a request, in order, and why it started where it did.
class ModelRoute {
  ModelRoute.fromJson(Map<String, dynamic> j)
    : task = j['task'] as String? ?? '',
      need = j['need'] as int,
      reason = j['reason'] as String? ?? '',
      attempts = _list(j['attempts'], Attempt.fromJson);
  final String task;
  final int need;
  final String reason;
  final List<Attempt> attempts;
}

class Answer {
  Answer.fromJson(Map<String, dynamic> j)
    : found = j['answer']['found'] as bool,
      text = j['answer']['answer'] as String,
      quote = j['answer']['quote'] as String,
      route = ModelRoute.fromJson(j['route'] as Map<String, dynamic>);
  final bool found;
  final String text;
  final String quote;
  final ModelRoute route;
}

class ModelStats {
  ModelStats.fromJson(Map<String, dynamic> j)
    : model = j['model'] as String,
      calls = j['calls'] as int,
      ok = j['ok'] as int,
      rejected = j['rejected'] as int,
      errors = j['errors'] as int,
      median = Duration(milliseconds: (j['median_ms'] as num).round()),
      cost = (j['cost_usd'] as num).toDouble();
  final String model;
  final int calls;
  final int ok;
  final int rejected;
  final int errors;
  final Duration median;
  final double cost;
}

List<T> _list<T>(Object? json, T Function(Map<String, dynamic>) make) => [
  for (final item in json as List? ?? []) make(item as Map<String, dynamic>),
];

class Api {
  Api(this._http, this._prefs);
  final http.Client _http;
  final SharedPreferences _prefs;

  Future<List<Note>> notes() async => _list(await _call('GET', 'notes'), Note.fromJson);

  Future<(Note, List<StudyCard>)> note(int id) async {
    final j = await _call('GET', 'notes/$id');
    return (Note.fromJson(j['note']), _list(j['cards'], StudyCard.fromJson));
  }

  Future<int> addNote(String title, String body) async =>
      (await _call('POST', 'notes', {'title': title, 'body': body}))['id'] as int;

  Future<void> deleteNote(int id) => _call('DELETE', 'notes/$id');

  Future<ModelRoute> makeCards(int note) async =>
      ModelRoute.fromJson((await _call('POST', 'notes/$note/cards'))['route']);

  Future<Answer> ask(int note, String question) async =>
      Answer.fromJson(await _call('POST', 'notes/$note/ask', {'question': question}));

  Future<List<StudyCard>> dueCards() async => _list(await _call('GET', 'reviews'), StudyCard.fromJson);

  Future<void> review(int card, String rating) => _call('POST', 'cards/$card/review', {'rating': rating});

  Future<(List<ModelStats>, List<ModelRoute>)> routes() async {
    final j = await _call('GET', 'routes');
    return (_list(j['models'], ModelStats.fromJson), _list(j['recent'], ModelRoute.fromJson));
  }

  Future<dynamic> _call(String method, String path, [Object? body]) async {
    final token = _prefs.getString('token') ?? await _register();
    var res = await _send(method, path, token, body);
    if (res.statusCode == 401) {
      // The server has forgotten this browser, for example after a new database.
      res = await _send(method, path, await _register(), body);
    }
    return _decode(res);
  }

  Future<String> _register() async {
    final token = _decode(await _send('POST', 'users', null, null))['token'] as String;
    await _prefs.setString('token', token);
    return token;
  }

  Future<http.Response> _send(String method, String path, String? token, Object? body) async {
    final req = http.Request(method, Uri.base.resolve('/v1/$path'));
    if (token != null) req.headers['Authorization'] = 'Bearer $token';
    if (body != null) req.body = jsonEncode(body);
    try {
      return await http.Response.fromStream(await _http.send(req));
    } on http.ClientException {
      throw ApiError('The server does not answer. Is it running?');
    }
  }

  dynamic _decode(http.Response res) {
    dynamic json;
    try {
      json = jsonDecode(utf8.decode(res.bodyBytes));
    } on FormatException {
      throw ApiError('The server sent something unexpected (status ${res.statusCode}).');
    }
    if (res.statusCode != 200) throw ApiError(json['error'] as String);
    return json;
  }
}
