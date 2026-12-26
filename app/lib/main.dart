import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'screens/notes.dart';
import 'screens/review.dart';
import 'screens/routes.dart';
import 'theme.dart';

// Riverpod would repeat failed calls by itself. Here the student decides.
void main() => runApp(ProviderScope(retry: (_, _) => null, child: const RecallRoute()));

class RecallRoute extends StatelessWidget {
  const RecallRoute({super.key});

  @override
  Widget build(BuildContext context) => MaterialApp(
    title: 'RecallRoute',
    theme: buildTheme(Brightness.light),
    darkTheme: buildTheme(Brightness.dark),
    home: const Shell(),
  );
}

class Shell extends StatefulWidget {
  const Shell({super.key});
  @override
  State<Shell> createState() => _ShellState();
}

class _ShellState extends State<Shell> {
  int _tab = 0;

  @override
  Widget build(BuildContext context) => Scaffold(
    body: const [NotesScreen(), ReviewScreen(), RoutesScreen()][_tab],
    bottomNavigationBar: NavigationBar(
      selectedIndex: _tab,
      onDestinationSelected: (i) => setState(() => _tab = i),
      destinations: const [
        NavigationDestination(icon: Icon(Icons.description_outlined), label: 'Notes'),
        NavigationDestination(icon: Icon(Icons.style_outlined), label: 'Review'),
        NavigationDestination(icon: Icon(Icons.route_outlined), label: 'Routes'),
      ],
    ),
  );
}
