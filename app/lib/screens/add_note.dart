import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../state.dart';
import '../widgets.dart';
import 'note.dart';

class AddNoteScreen extends ConsumerStatefulWidget {
  const AddNoteScreen({super.key});
  @override
  ConsumerState<AddNoteScreen> createState() => _AddNoteScreenState();
}

class _AddNoteScreenState extends ConsumerState<AddNoteScreen> {
  final _title = TextEditingController();
  final _body = TextEditingController();
  String? _problem;
  bool _saving = false;

  @override
  void dispose() {
    _title.dispose();
    _body.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _problem = null;
    });
    try {
      final id = await (await ref.read(apiProvider.future)).addNote(_title.text, _body.text);
      ref.invalidate(notesProvider);
      if (!mounted) return;
      await Navigator.pushReplacement(context, MaterialPageRoute<void>(builder: (_) => NoteScreen(id)));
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
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Add notes')),
    body: Reading(
      children: [
        TextField(
          controller: _title,
          maxLength: 120,
          decoration: const InputDecoration(labelText: 'Title', hintText: 'Photosynthesis', counterText: ''),
        ),
        const SizedBox(height: 14),
        TextField(
          controller: _body,
          minLines: 10,
          maxLines: 20,
          maxLength: 8000,
          decoration: const InputDecoration(labelText: 'Your notes', alignLabelWithHint: true),
        ),
        if (_problem != null) ...[Problem(_problem!), const SizedBox(height: 14)],
        FilledButton(onPressed: _saving ? null : _save, child: const Text('Save notes')),
      ],
    ),
  );
}
