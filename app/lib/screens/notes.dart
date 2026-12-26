import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api.dart';
import '../state.dart';
import '../theme.dart';
import '../widgets.dart';
import '../words.dart';
import 'add_note.dart';
import 'note.dart';

class NotesScreen extends ConsumerWidget {
  const NotesScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) => Scaffold(
    appBar: AppBar(title: const Text('RecallRoute')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => const AddNoteScreen())),
      icon: const Icon(Icons.add),
      label: const Text('Add notes'),
    ),
    body: Loaded(
      value: ref.watch(notesProvider),
      retry: () => ref.invalidate(notesProvider),
      builder: (notes) => Reading(
        children: [
          if (notes.isEmpty) ...[
            const SizedBox(height: 48),
            Text('What are you studying?', style: context.text.headlineMedium),
            const SizedBox(height: 10),
            Text(
              'Paste your notes. You get flashcards, a quiz and answers, and each of them shows the sentence in your '
              'notes that proves it.',
              style: context.text.bodyLarge,
            ),
          ],
          for (final note in notes) _NoteTile(note),
          const SizedBox(height: 60),
        ],
      ),
    ),
  );
}

class _NoteTile extends StatelessWidget {
  const _NoteTile(this.note);
  final Note note;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 10),
    child: Material(
      color: context.colors.surfaceContainerLow,
      borderRadius: BorderRadius.circular(12),
      child: ListTile(
        contentPadding: const EdgeInsets.symmetric(horizontal: 18, vertical: 6),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
        title: Text(note.title, style: context.text.titleMedium),
        subtitle: Text(note.cards == 0 ? 'No cards yet' : count(note.cards, 'card')),
        trailing: note.due == 0
            ? null
            : Text('${note.due} due', style: context.text.titleSmall?.copyWith(color: context.route.ok)),
        onTap: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => NoteScreen(note.id))),
      ),
    ),
  );
}
