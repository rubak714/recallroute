import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'api.dart';
import 'theme.dart';
import 'words.dart';

/// Keeps lines short enough to read on a wide screen.
class Reading extends StatelessWidget {
  const Reading({super.key, required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => SafeArea(
    child: SingleChildScrollView(
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 680),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(20, 12, 20, 40),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
          ),
        ),
      ),
    ),
  );
}

/// Shows loading, an error with a way out, or the data.
class Loaded<T> extends StatelessWidget {
  const Loaded({super.key, required this.value, required this.retry, required this.builder});
  final AsyncValue<T> value;
  final VoidCallback retry;
  final Widget Function(T) builder;

  @override
  Widget build(BuildContext context) => switch (value) {
    AsyncValue(hasValue: true, :final value) => builder(value as T),
    AsyncError(:final error) => Reading(
      children: [
        const SizedBox(height: 60),
        Problem('$error'),
        const SizedBox(height: 12),
        Center(
          child: FilledButton(onPressed: retry, child: const Text('Try again')),
        ),
      ],
    ),
    _ => const Center(child: CircularProgressIndicator()),
  };
}

class Problem extends StatelessWidget {
  const Problem(this.message, {super.key});
  final String message;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(Icons.error_outline, color: context.colors.error),
        const SizedBox(width: 10),
        Expanded(child: Text(message)),
      ],
    ),
  );
}

/// The sentence from the notes that proves a card or an answer.
class Quote extends StatelessWidget {
  const Quote(this.quote, {super.key});
  final String quote;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.all(14),
    decoration: BoxDecoration(color: context.colors.surfaceContainerHigh, borderRadius: BorderRadius.circular(10)),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('From your notes', style: context.text.labelMedium?.copyWith(color: context.colors.onSurfaceVariant)),
        const SizedBox(height: 4),
        Text(quote, style: context.text.bodyMedium),
      ],
    ),
  );
}

/// Draws the way of a request like a transit line: one stop for each model it
/// was sent to, ending where the answer was accepted.
class RouteLine extends StatelessWidget {
  const RouteLine(this.route, {super.key});
  final ModelRoute route;

  @override
  Widget build(BuildContext context) {
    final start = route.need > 1 ? 'Starts at a large model' : 'Starts at a small model';
    return Column(
      children: [
        _Stop(
          icon: Icons.circle_outlined,
          color: context.colors.onSurface,
          title: start,
          detail: route.reason,
          last: route.attempts.isEmpty,
        ),
        for (final (i, a) in route.attempts.indexed)
          _Stop(
            icon: switch (a.outcome) {
              'ok' => Icons.check_circle,
              'rejected' => Icons.remove_circle_outline,
              _ => Icons.cancel_outlined,
            },
            color: switch (a.outcome) {
              'ok' => context.route.ok,
              'rejected' => context.route.rejected,
              _ => context.route.error,
            },
            title: a.model,
            trailing: seconds(a.latency),
            detail: switch (a.outcome) {
              'ok' => 'Accepted, your notes prove it',
              'rejected' => 'Rejected: ${a.reason}',
              _ => 'Failed: ${a.reason}',
            },
            last: i == route.attempts.length - 1,
          ),
      ],
    );
  }
}

class _Stop extends StatelessWidget {
  const _Stop({
    required this.icon,
    required this.color,
    required this.title,
    required this.detail,
    required this.last,
    this.trailing = '',
  });
  final IconData icon;
  final Color color;
  final String title;
  final String detail;
  final String trailing;
  final bool last;

  @override
  Widget build(BuildContext context) => IntrinsicHeight(
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Column(
          children: [
            Icon(icon, color: color, size: 22),
            if (!last) Expanded(child: Container(width: 4, color: context.route.track)),
          ],
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Padding(
            padding: EdgeInsets.only(bottom: last ? 0 : 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(child: Text(title, style: context.text.titleSmall)),
                    Text(trailing, style: context.text.bodySmall),
                  ],
                ),
                if (detail.isNotEmpty)
                  Text(detail, style: context.text.bodySmall?.copyWith(color: context.colors.onSurfaceVariant)),
              ],
            ),
          ),
        ),
      ],
    ),
  );
}
