import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api.dart';
import '../state.dart';
import '../theme.dart';
import '../widgets.dart';
import '../words.dart';

class RoutesScreen extends ConsumerWidget {
  const RoutesScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) => Scaffold(
    appBar: AppBar(title: const Text('Routes')),
    body: Loaded(
      value: ref.watch(routesProvider),
      retry: () => ref.invalidate(routesProvider),
      builder: (data) => Reading(
        children: [
          Text(
            data.$1.isEmpty ? 'Ask a question or make cards. Then you can see here which model did the work.' : 'Every request takes the smallest model that should manage it. A rejected answer goes to a larger one.',
            style: context.text.bodyLarge,
          ),
          const SizedBox(height: 24),
          for (final m in data.$1) _ModelRow(m),
          if (data.$2.isNotEmpty) ...[
            const SizedBox(height: 24),
            Text('Last requests', style: context.text.titleLarge),
          ],
          for (final r in data.$2) ...[
            const SizedBox(height: 20),
            Text(r.task == 'cards' ? 'Cards' : 'Question', style: context.text.titleMedium),
            const SizedBox(height: 8),
            RouteLine(r),
          ],
        ],
      ),
    ),
  );
}

class _ModelRow extends StatelessWidget {
  const _ModelRow(this.stats);
  final ModelStats stats;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 18),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(child: Text(stats.model, style: context.text.titleMedium)),
            Text('${seconds(stats.median)} typical, ${dollars(stats.cost)}', style: context.text.bodySmall),
          ],
        ),
        const SizedBox(height: 6),
        ClipRRect(
          borderRadius: BorderRadius.circular(4),
          child: SizedBox(
            height: 10,
            child: Row(
              children: [
                for (final (n, color) in [
                  (stats.ok, context.route.ok),
                  (stats.rejected, context.route.rejected),
                  (stats.errors, context.route.error),
                ])
                  if (n > 0)
                    Expanded(
                      flex: n,
                      child: Container(color: color),
                    ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 4),
        Text('${stats.ok} accepted, ${stats.rejected} rejected, ${stats.errors} failed', style: context.text.bodySmall),
      ],
    ),
  );
}
