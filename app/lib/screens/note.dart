import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api.dart';
import '../state.dart';
import '../theme.dart';
import '../widgets.dart';
import '../words.dart';
import 'quiz.dart';

class NoteScreen extends ConsumerStatefulWidget {
  const NoteScreen(this.id, {super.key});
  final int id;
  @override
  ConsumerState<NoteScreen> createState() => _NoteScreenState();
}

class _NoteScreenState extends ConsumerState<NoteScreen> {
  final _question = TextEditingController();
  String? _waitingFor; // 'cards' or 'answer'
  String? _problem;
  Answer? _answer;
  ModelRoute? _cardsRoute;

  @override
  void dispose() {
    _question.dispose();
    super.dispose();
  }

  Future<void> _run(String what, Future<void> Function(Api) work) async {
    setState(() {
      _waitingFor = what;
      _problem = null;
    });
    String? problem;
    try {
      await work(await ref.read(apiProvider.future));
    } catch (e) {
      problem = '$e';
    }
    if (!mounted) return;
    setState(() {
      _waitingFor = null;
      _problem = problem;
    });
  }

  void _makeCards() => _run('cards', (api) async {
    _cardsRoute = await api.makeCards(widget.id);
    ref.invalidate(noteProvider(widget.id));
    ref.invalidate(notesProvider);
    ref.invalidate(reviewProvider);
  });

  void _ask() {
    if (_question.text.trim().isEmpty) return;
    _run('answer', (api) async {
      _answer = null;
      _answer = await api.ask(widget.id, _question.text);
    });
  }

  Future<void> _delete() async {
    final sure = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete these notes?'),
        content: const Text('Their cards and your progress go too.'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Keep')),
          FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Delete notes')),
        ],
      ),
    );
    if (sure != true) return;
    await _run('delete', (api) async {
      await api.deleteNote(widget.id);
      ref.invalidate(notesProvider);
      ref.invalidate(reviewProvider);
      if (mounted) Navigator.pop(context);
    });
  }

  @override
  Widget build(BuildContext context) {
    final data = ref.watch(noteProvider(widget.id));
    return Scaffold(
      appBar: AppBar(
        title: Text(data.value?.$1.title ?? ''),
        actions: [
          IconButton(onPressed: _delete, icon: const Icon(Icons.delete_outline), tooltip: 'Delete notes'),
          const SizedBox(width: 8),
        ],
      ),
      body: Loaded(
        value: data,
        retry: () => ref.invalidate(noteProvider(widget.id)),
        builder: (data) => _content(data.$1, data.$2),
      ),
    );
  }

  Widget _content(Note note, List<StudyCard> cards) {
    final busy = _waitingFor != null;
    return Reading(
      children: [
        if (_problem != null) ...[Problem(_problem!), const SizedBox(height: 16)],
        TextField(
          controller: _question,
          maxLength: 500,
          onSubmitted: (_) => busy ? null : _ask(),
          decoration: InputDecoration(
            labelText: 'Ask your notes',
            counterText: '',
            suffixIcon: IconButton(
              onPressed: busy ? null : _ask,
              icon: const Icon(Icons.arrow_forward),
              tooltip: 'Ask',
            ),
          ),
        ),
        if (_waitingFor == 'answer') const _Waiting('Looking for the answer in your notes'),
        if (_answer case final answer?) ...[const SizedBox(height: 16), AnswerView(answer)],
        const SizedBox(height: 32),
        Row(
          children: [
            Expanded(child: Text('Cards', style: context.text.titleLarge)),
            if (cards.length >= 2)
              OutlinedButton(
                onPressed: () => Navigator.push(
                  context,
                  MaterialPageRoute<void>(
                    builder: (_) => QuizScreen(title: note.title, cards: cards),
                  ),
                ),
                child: const Text('Start quiz'),
              ),
          ],
        ),
        const SizedBox(height: 8),
        if (cards.isEmpty && _waitingFor != 'cards')
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(onPressed: busy ? null : _makeCards, child: const Text('Make cards')),
          ),
        if (_waitingFor == 'cards') const _Waiting('Writing cards and checking them against your notes'),
        if (_cardsRoute case final route?) ...[RouteLine(route), const SizedBox(height: 12)],
        for (final card in cards)
          ExpansionTile(
            tilePadding: EdgeInsets.zero,
            shape: const Border(),
            title: Text(card.question),
            childrenPadding: const EdgeInsets.only(bottom: 14),
            expandedCrossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(card.answer, style: context.text.titleMedium),
              const SizedBox(height: 8),
              Quote(card.quote),
            ],
          ),
        const SizedBox(height: 32),
        Text('Notes', style: context.text.titleLarge),
        const SizedBox(height: 8),
        SelectableText(note.body, style: context.text.bodyLarge),
      ],
    );
  }
}

class _Waiting extends StatefulWidget {
  const _Waiting(this.message);
  final String message;
  @override
  State<_Waiting> createState() => _WaitingState();
}

/// Counts the seconds, because a model on a laptop can need a minute. There is no
/// moving bar on purpose: drawing it took so much processor time that a model on
/// the same computer became three times slower.
class _WaitingState extends State<_Waiting> {
  final _start = DateTime.now();
  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 16),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        StreamBuilder<int>(
          stream: Stream.periodic(const Duration(seconds: 1), (_) => DateTime.now().difference(_start).inSeconds),
          builder: (_, s) => Text('${widget.message} (${count(s.data ?? 0, 'second')})'),
        ),
      ],
    ),
  );
}

class AnswerView extends StatelessWidget {
  const AnswerView(this.answer, {super.key});
  final Answer answer;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (answer.found) ...[
          Text(answer.text, style: context.text.titleMedium?.copyWith(height: 1.4)),
          const SizedBox(height: 12),
          Quote(answer.quote),
        ] else
          Text('Your notes do not answer this.', style: context.text.titleMedium),
        const SizedBox(height: 16),
        RouteLine(answer.route),
      ],
    ),
  );
}
