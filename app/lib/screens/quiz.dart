import 'dart:math';

import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../theme.dart';
import '../widgets.dart';

/// Multiple choice practice. It does not change when a card comes back,
/// because recognising an answer is easier than remembering it.
class QuizScreen extends StatefulWidget {
  const QuizScreen({super.key, required this.title, required this.cards, this.random});
  final String title;
  final List<StudyCard> cards;
  final Random? random;
  @override
  State<QuizScreen> createState() => _QuizScreenState();
}

class _QuizScreenState extends State<QuizScreen> {
  late final _cards = [...widget.cards]..shuffle(widget.random);
  late final _options = [
    for (final c in _cards) [c.answer, ...c.wrong]..shuffle(widget.random),
  ];
  int _at = 0;
  int _right = 0;
  String? _picked;

  void _pick(String option) => setState(() {
    _picked = option;
    if (option == _cards[_at].answer) _right++;
  });

  void _next() => setState(() {
    _at++;
    _picked = null;
  });

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text('Quiz: ${widget.title}')),
    body: _at == _cards.length ? _result(context) : _questionView(context, _cards[_at]),
  );

  Widget _result(BuildContext context) => Reading(
    children: [
      const SizedBox(height: 48),
      Text('$_right of ${_cards.length} right', style: context.text.headlineMedium),
      const SizedBox(height: 24),
      FilledButton(onPressed: () => Navigator.pop(context), child: const Text('Back to the notes')),
    ],
  );

  Widget _questionView(BuildContext context, StudyCard card) => Reading(
    children: [
      Text('Question ${_at + 1} of ${_cards.length}', style: context.text.bodyMedium),
      const SizedBox(height: 20),
      Text(card.question, style: context.text.headlineSmall),
      const SizedBox(height: 20),
      for (final option in _options[_at])
        Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: _Option(
            option,
            onTap: _picked == null ? () => _pick(option) : null,
            mark: _picked == null
                ? null
                : option == card.answer
                ? true
                : option == _picked
                ? false
                : null,
          ),
        ),
      if (_picked != null) ...[
        const SizedBox(height: 6),
        Quote(card.quote),
        const SizedBox(height: 20),
        FilledButton(onPressed: _next, child: Text(_at + 1 == _cards.length ? 'See your result' : 'Next question')),
      ],
    ],
  );
}

class _Option extends StatelessWidget {
  const _Option(this.text, {required this.onTap, required this.mark});
  final String text;
  final VoidCallback? onTap;

  /// true for the right answer, false for a wrong pick, null for everything else.
  final bool? mark;

  @override
  Widget build(BuildContext context) {
    final color = switch (mark) {
      true => context.route.ok,
      false => context.route.error,
      null => context.colors.outlineVariant,
    };
    return Material(
      color: Colors.transparent,
      shape: RoundedRectangleBorder(
        side: BorderSide(color: color, width: mark == null ? 1 : 2),
        borderRadius: BorderRadius.circular(12),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
          child: Row(
            children: [
              Expanded(child: Text(text, style: context.text.bodyLarge)),
              if (mark == true) Icon(Icons.check, color: color, semanticLabel: 'right'),
              if (mark == false) Icon(Icons.close, color: color, semanticLabel: 'wrong'),
            ],
          ),
        ),
      ),
    );
  }
}
