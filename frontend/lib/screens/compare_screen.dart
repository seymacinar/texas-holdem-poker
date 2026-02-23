import 'package:flutter/material.dart';
import '../api/poker_api.dart';

class CompareScreen extends StatefulWidget {
  const CompareScreen({super.key, required this.api});

  final PokerApi api;

  @override
  State<CompareScreen> createState() => _CompareScreenState();
}

class _CompareScreenState extends State<CompareScreen> {
  final _p1Controller = TextEditingController(text: 'HA, HK');
  final _p2Controller = TextEditingController(text: 'SA, SK');
  final _communityController =
      TextEditingController(text: 'HQ, HJ, HT, C9, D2');
  String? _result;
  String? _error;
  bool _loading = false;

  @override
  void dispose() {
    _p1Controller.dispose();
    _p2Controller.dispose();
    _communityController.dispose();
    super.dispose();
  }

  List<String> _parseCards(String s) {
    return s
        .split(RegExp(r'[,;\s]+'))
        .map((e) => e.trim().toUpperCase())
        .where((e) => e.isNotEmpty)
        .toList();
  }

  Future<void> _compare() async {
    setState(() {
      _error = null;
      _result = null;
      _loading = true;
    });

    try {
      final p1 = _parseCards(_p1Controller.text);
      final p2 = _parseCards(_p2Controller.text);
      final community = _parseCards(_communityController.text);

      if (p1.length != 2 || p2.length != 2) {
        throw PokerApiException('Each player needs exactly 2 hole cards');
      }
      if (community.length != 5) {
        throw PokerApiException('Enter exactly 5 community cards');
      }

      final resp = await widget.api.compare(
        CompareRequest(
          player1HoleCards: p1,
          player2HoleCards: p2,
          communityCards: community,
        ),
      );

      final p1Hand = resp.player1Hand['rank_name'] ?? 'Unknown';
      final p2Hand = resp.player2Hand['rank_name'] ?? 'Unknown';

      setState(() {
        _result =
            'Player 1: $p1Hand\nPlayer 2: $p2Hand\nWinner: ${resp.winner}';
        _loading = false;
      });
    } on PokerApiException catch (e) {
      setState(() {
        _error = e.message;
        _loading = false;
      });
    } catch (e) {
      setState(() {
        _error = 'Failed to connect: $e';
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Hand Comparison',
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                  const SizedBox(height: 16),
                  TextField(
                    controller: _p1Controller,
                    decoration: const InputDecoration(
                      labelText: 'Player 1 hole cards',
                      hintText: 'HA, HK',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _p2Controller,
                    decoration: const InputDecoration(
                      labelText: 'Player 2 hole cards',
                      hintText: 'SA, SK',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _communityController,
                    decoration: const InputDecoration(
                      labelText: 'Community cards (5)',
                      hintText: 'HQ, HJ, HT, C9, D2',
                    ),
                  ),
                  const SizedBox(height: 16),
                  FilledButton.icon(
                    onPressed: _loading ? null : _compare,
                    icon: _loading
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.compare_arrows),
                    label: Text(_loading ? 'Comparing...' : 'Compare'),
                  ),
                ],
              ),
            ),
          ),
          if (_error != null) ...[
            const SizedBox(height: 16),
            Card(
              color: Colors.red.shade50,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Text(_error!, style: TextStyle(color: Colors.red.shade900)),
              ),
            ),
          ],
          if (_result != null) ...[
            const SizedBox(height: 16),
            Card(
              color: Colors.green.shade50,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: SelectableText(
                  _result!,
                  style: TextStyle(
                    color: Colors.green.shade900,
                    fontFamily: 'monospace',
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
