import 'package:flutter_test/flutter_test.dart';
import 'package:recallroute/words.dart';

void main() {
  test('intervals read like a person would say them', () {
    expect(away(const Duration(seconds: 20)), '1 min');
    expect(away(const Duration(minutes: 10)), '10 min');
    expect(away(const Duration(hours: 24)), '1 day');
    expect(away(const Duration(days: 8)), '8 days');
    expect(away(const Duration(days: 90)), '3 months');
  });

  test('small numbers are not rounded to zero', () {
    expect(seconds(const Duration(milliseconds: 3)), 'under 0.1 s');
    expect(seconds(const Duration(milliseconds: 1540)), '1.5 s');
    expect(dollars(0), 'free');
    expect(dollars(0.0002), r'$0.0002');
  });
}
