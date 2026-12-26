/// Turns numbers into short words for buttons and labels.
library;

/// "10 min", "3 days": when a card comes back.
String away(Duration d) {
  if (d.inMinutes < 60) return '${d.inMinutes < 1 ? 1 : d.inMinutes} min';
  if (d.inHours < 24) return '${d.inHours} h';
  if (d.inDays < 60) return d.inDays == 1 ? '1 day' : '${d.inDays} days';
  return '${(d.inDays / 30).round()} months';
}

/// "0.8 s": how long a model took.
String seconds(Duration d) =>
    d.inMilliseconds < 50 ? 'under 0.1 s' : '${(d.inMilliseconds / 1000).toStringAsFixed(1)} s';

String dollars(double usd) => usd == 0 ? 'free' : '\$${usd.toStringAsFixed(4)}';

String count(int n, String one) => n == 1 ? '1 $one' : '$n ${one}s';
