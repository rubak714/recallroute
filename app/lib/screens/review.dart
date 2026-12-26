import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api.dart';
import '../state.dart';
import '../theme.dart';
import '../widgets.dart';
import '../words.dart';

class ReviewScreen extends ConsumerWidget {
  const ReviewScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) => Scaffold(
    appBar: AppBar(title: const Text('Review')),
    body: Loaded(
      value: ref.watch(reviewProvider),
      retry: () => ref.invalidate(reviewProvider),
      builder: (cards) => cards.isEmpty
          ? Reading(
              children: [
                const SizedBox(height: 48),
                Text('Nothing is due.', style: context.text.headlineMedium),
                const SizedBox(height: 10),
                Text('Cards come back shortly before you would forget them.', style: context.text.bodyLarge),
              ],
            )
          // The key gives every card a fresh state, so the answer starts hidden.
          : _CardView(cards.first, left: cards.length, key: ValueKey(cards.first.id)),
    ),
  );
}

class _CardView extends ConsumerStatefulWidget {
  const _CardView(this.card, {required this.left, super.key});
  final StudyCard card;
  final int left;
  @override
  ConsumerState<_CardView> createState() => _CardViewState();
}

class _CardViewState extends ConsumerState<_CardView> {
  bool _shown = false;
  bool _saving = false;
  String? _problem;

  Future<void> _rate(String rating) async {
    setState(() => _saving = true);
    try {
      await ref.read(reviewProvider.notifier).rate(rating);
    } catch (e) {
      if (mounted) {
        setState(() {
          _saving = false;
          _problem = '$e';
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final card = widget.card;
    return Reading(
      children: [
        Text('${count(widget.left, 'card')} left', style: context.text.bodyMedium),
        const SizedBox(height: 28),
        Text(card.question, style: context.text.headlineSmall),
        const SizedBox(height: 28),
        if (_problem != null) ...[Problem(_problem!), const SizedBox(height: 16)],
        if (!_shown)
          FilledButton(onPressed: () => setState(() => _shown = true), child: const Text('Show answer'))
        else ...[
          Text(card.answer, style: context.text.titleLarge?.copyWith(color: context.route.ok)),
          const SizedBox(height: 14),
          Quote(card.quote),
          const SizedBox(height: 28),
          Text('How well did you know it?', style: context.text.titleSmall),
          const SizedBox(height: 10),
          Row(
            children: [
              for (final (rating, label) in const [
                ('again', 'Again'),
                ('hard', 'Hard'),
                ('good', 'Good'),
                ('easy', 'Easy'),
              ])
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 3),
                    child: FilledButton.tonal(
                      style: FilledButton.styleFrom(
                        padding: const EdgeInsets.symmetric(vertical: 12),
                        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                      ),
                      onPressed: _saving ? null : () => _rate(rating),
                      child: Column(
                        children: [
                          Text(label),
                          Text(away(card.next[rating]!), style: context.text.bodySmall),
                        ],
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ],
    );
  }
}
