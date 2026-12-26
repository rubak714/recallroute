import 'package:material_ui/material_ui.dart';

/// Colours with a fixed meaning. Every one of them is also said in words or
/// with an icon, so nothing depends on telling colours apart.
class RouteColors extends ThemeExtension<RouteColors> {
  const RouteColors({required this.ok, required this.rejected, required this.error, required this.track});
  final Color ok;
  final Color rejected;
  final Color error;
  final Color track;

  static const light = RouteColors(
    ok: Color(0xFF00754A),
    rejected: Color(0xFFA85100),
    error: Color(0xFFB3261E),
    track: Color(0xFFC5CEC9),
  );
  static const dark = RouteColors(
    ok: Color(0xFF5FD3A0),
    rejected: Color(0xFFFFB068),
    error: Color(0xFFFFB4AB),
    track: Color(0xFF44524B),
  );

  @override
  RouteColors copyWith() => this;
  @override
  RouteColors lerp(RouteColors? other, double t) => t < 0.5 ? this : other ?? this;
}

extension RouteTheme on BuildContext {
  RouteColors get route => Theme.of(this).extension<RouteColors>()!;
  TextTheme get text => Theme.of(this).textTheme;
  ColorScheme get colors => Theme.of(this).colorScheme;
}

ThemeData buildTheme(Brightness brightness) {
  final dark = brightness == Brightness.dark;
  final scheme = ColorScheme.fromSeed(
    seedColor: const Color(0xFF00754A),
    brightness: brightness,
    dynamicSchemeVariant: DynamicSchemeVariant.fidelity,
    surface: dark ? const Color(0xFF111A16) : const Color(0xFFF7F9F6),
    onSurface: dark ? const Color(0xFFE6EDE8) : const Color(0xFF14211B),
  );
  final base = ThemeData(colorScheme: scheme, fontFamily: 'Figtree');
  TextStyle? heading(TextStyle? s) =>
      s?.copyWith(fontFamily: 'Bricolage Grotesque', fontWeight: FontWeight.w700, letterSpacing: -0.4);
  return base.copyWith(
    textTheme: base.textTheme.copyWith(
      headlineMedium: heading(base.textTheme.headlineMedium),
      headlineSmall: heading(base.textTheme.headlineSmall),
      titleLarge: heading(base.textTheme.titleLarge),
      titleMedium: base.textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w600),
      bodyLarge: base.textTheme.bodyLarge?.copyWith(height: 1.5),
      bodyMedium: base.textTheme.bodyMedium?.copyWith(height: 1.45),
    ),
    extensions: [dark ? RouteColors.dark : RouteColors.light],
    appBarTheme: AppBarThemeData(
      backgroundColor: scheme.surface,
      scrolledUnderElevation: 0,
      titleTextStyle: heading(base.textTheme.titleLarge)?.copyWith(fontSize: 22, color: scheme.onSurface),
    ),
    inputDecorationTheme: const InputDecorationThemeData(border: OutlineInputBorder()),
  );
}
