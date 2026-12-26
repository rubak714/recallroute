import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

import 'api.dart';

final apiProvider = FutureProvider<Api>((ref) async {
  return Api(http.Client(), await SharedPreferences.getInstance());
});

final notesProvider = FutureProvider.autoDispose<List<Note>>((ref) async {
  return (await ref.watch(apiProvider.future)).notes();
});

final noteProvider = FutureProvider.autoDispose.family<(Note, List<StudyCard>), int>((ref, id) async {
  return (await ref.watch(apiProvider.future)).note(id);
});

final routesProvider = FutureProvider.autoDispose<(List<ModelStats>, List<ModelRoute>)>((ref) async {
  return (await ref.watch(apiProvider.future)).routes();
});

/// The cards that are still open in this round.
final reviewProvider = AsyncNotifierProvider.autoDispose<ReviewRound, List<StudyCard>>(ReviewRound.new);

class ReviewRound extends AsyncNotifier<List<StudyCard>> {
  @override
  Future<List<StudyCard>> build() async => (await ref.watch(apiProvider.future)).dueCards();

  /// Saves the rating first. The card only leaves the round when that worked.
  Future<void> rate(String rating) async {
    final cards = await future;
    await (await ref.read(apiProvider.future)).review(cards.first.id, rating);
    state = AsyncData(cards.sublist(1));
    ref.invalidate(notesProvider);
    ref.invalidate(noteProvider);
  }
}
