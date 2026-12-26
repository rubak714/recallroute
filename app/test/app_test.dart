import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:recallroute/api.dart';
import 'package:recallroute/main.dart';
import 'package:recallroute/state.dart';
import 'package:shared_preferences/shared_preferences.dart';

const quote = 'The light reactions take place in the thylakoid membrane.';
const note = {'id': 1, 'title': 'Photosynthesis', 'body': quote, 'cards': 2, 'due': 2};

Map<String, Object> card(int id) => {
  'id': id,
  'question': 'Question $id?',
  'answer': 'Right $id',
  'wrong': ['Wrong a', 'Wrong b', 'Wrong c'],
  'quote': quote,
  'next': {'again': 60, 'hard': 360, 'good': 600, 'easy': 691200},
};

Map<String, Object> attempt(String model, String outcome, [String reason = '']) => {
  'model': model,
  'tier': 1,
  'outcome': outcome,
  'reason': reason,
  'latency_ms': 1500,
  'cost_usd': 0,
};

/// Starts the app against a pretend server. Replies are JSON, or a status code.
Future<List<String>> start(WidgetTester tester, Map<String, Object> replies) async {
  final calls = <String>[];
  SharedPreferences.setMockInitialValues({'token': 't'});
  final client = MockClient((req) async {
    final call = '${req.method} ${req.url.path.replaceFirst('/v1/', '')}';
    calls.add('$call ${req.body}'.trim());
    final reply = replies[call];
    return reply is int
        ? http.Response('{"error":"The database is asleep"}', reply)
        : http.Response.bytes(utf8.encode(jsonEncode(reply)), 200);
  });
  final prefs = await SharedPreferences.getInstance();
  await tester.pumpWidget(
    ProviderScope(
      retry: (_, _) => null,
      overrides: [apiProvider.overrideWith((ref) => Api(client, prefs))],
      child: const RecallRoute(),
    ),
  );
  await tester.pumpAndSettle();
  return calls;
}

void main() {
  testWidgets('a new student sees what to do first', (tester) async {
    await start(tester, {'GET notes': <Object>[]});
    expect(find.text('What are you studying?'), findsOneWidget);
    expect(find.text('Add notes'), findsOneWidget);
  });

  testWidgets('an answer shows its proof and the way it took', (tester) async {
    await start(tester, {
      'GET notes': [note],
      'GET notes/1': {'note': note, 'cards': <Object>[]},
      'POST notes/1/ask': {
        'answer': {'found': true, 'answer': 'In the thylakoid membrane.', 'quote': quote},
        'route': {
          'need': 1,
          'reason': 'asks for one fact',
          'attempts': [attempt('small', 'rejected', 'the quote is not in the notes'), attempt('large', 'ok')],
        },
      },
    });
    await tester.tap(find.text('Photosynthesis'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), 'Where?');
    await tester.tap(find.byTooltip('Ask'));
    await tester.pumpAndSettle();
    expect(find.text('In the thylakoid membrane.'), findsOneWidget);
    expect(find.text('From your notes'), findsOneWidget);
    expect(find.text('Rejected: the quote is not in the notes'), findsOneWidget);
    expect(find.text('Accepted, your notes prove it'), findsOneWidget);
  });

  testWidgets('a review hides the answer, saves the rating and goes on', (tester) async {
    final calls = await start(tester, {
      'GET notes': [note],
      'GET reviews': [card(1), card(2)],
      'POST cards/1/review': {'due': '2027-01-01T00:00:00Z'},
    });
    await tester.tap(find.text('Review'));
    await tester.pumpAndSettle();
    expect(find.text('Right 1'), findsNothing);
    await tester.tap(find.text('Show answer'));
    await tester.pumpAndSettle();
    expect(find.text('Right 1'), findsOneWidget);
    expect(find.text('8 days'), findsOneWidget);
    await tester.tap(find.text('Good'));
    await tester.pumpAndSettle();
    expect(calls, contains('POST cards/1/review {"rating":"good"}'));
    expect(find.text('Question 2?'), findsOneWidget);
    expect(find.text('Right 2'), findsNothing);
  });

  testWidgets('a rating that was not saved keeps the card', (tester) async {
    await start(tester, {
      'GET notes': [note],
      'GET reviews': [card(1), card(2)],
      'POST cards/1/review': 500,
    });
    await tester.tap(find.text('Review'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Show answer'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Easy'));
    await tester.pumpAndSettle();
    expect(find.text('The database is asleep'), findsOneWidget);
    expect(find.text('Question 1?'), findsOneWidget);
  });

  testWidgets('the quiz counts right answers and marks wrong ones', (tester) async {
    await start(tester, {
      'GET notes': [note],
      'GET notes/1': {
        'note': note,
        'cards': [card(1), card(2)],
      },
    });
    await tester.tap(find.text('Photosynthesis'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Start quiz'));
    await tester.pumpAndSettle();
    await tester.tap(find.textContaining('Right'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Next question'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Wrong a'));
    await tester.pumpAndSettle();
    expect(find.bySemanticsLabel(RegExp(r'\nwrong$')), findsOneWidget);
    await tester.tap(find.text('See your result'));
    await tester.pumpAndSettle();
    expect(find.text('1 of 2 right'), findsOneWidget);
  });

  testWidgets('a broken server gives a way out', (tester) async {
    final calls = await start(tester, {'GET notes': 500});
    expect(find.text('The database is asleep'), findsOneWidget);
    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();
    expect(calls.length, 2);
  });
}
