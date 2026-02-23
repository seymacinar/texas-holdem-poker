import 'package:flutter/material.dart';
import '../api/poker_api.dart';

class ProbabilityScreen extends StatefulWidget {
  const ProbabilityScreen({super.key, required this.api});

  final PokerApi api;

  @override
  State<ProbabilityScreen> createState() => _ProbabilityScreenState();
}

class _ProbabilityScreenState extends State<ProbabilityScreen> {
  final _holeController = TextEditingController(text: 'HA, HK');
  final _communityController = TextEditingController(text: '');
  final _playersController = TextEditingController(text: '2');
  final _simulationsController = TextEditingController(text: '10000');
  String? _result;
  String? _error;
  bool _loading = false;

  @override
  void dispose() {
    _holeController.dispose();
    _communityController.dispose();
    _playersController.dispose();
    _simulationsController.dispose();
    super.dispose();
  }

  List<String> _parseCards(String s) {
    return s
        .split(RegExp(r'[,;\s]+'))
        .map((e) => e.trim().toUpperCase())
        .where((e) => e.isNotEmpty)
        .toList();
  }

  Future<void> _calculate() async {
    setState(() {
      _error = null;
      _result = null;
      _loading = true;
    });

    try {
      final hole = _parseCards(_holeController.text);
      final community = _parseCards(_communityController.text);
      final numPlayers = int.tryParse(_playersController.text) ?? 2;
      final numSims = int.tryParse(_simulationsController.text) ?? 10000;

      if (hole.length != 2) {
        throw PokerApiException('Enter exactly 2 hole cards');
      }
      if (community.length > 5) {
        throw PokerApiException('Community cards: 0 to 5');
      }
      if (numPlayers < 2) {
        throw PokerApiException('Number of players must be at least 2');
      }
      if (numSims < 100) {
        throw PokerApiException('Use at least 100 simulations');
      }

      final resp = await widget.api.probability(
        ProbabilityRequest(
          holeCards: hole,
          communityCards: community,
          numPlayers: numPlayers,
          numSimulations: numSims,
        ),
      );

      setState(() {
        _result =
            'Win probability: ${(resp.winProbability * 100).toStringAsFixed(2)}%';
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
                    'Monte Carlo Win Probability',
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                  const SizedBox(height: 8),
                  const Text(
                    'Estimate your winning chance using Monte Carlo simulation.',
                    style: TextStyle(color: Colors.grey, fontSize: 12),
                  ),
                  const SizedBox(height: 16),
                  TextField(
                    controller: _holeController,
                    decoration: const InputDecoration(
                      labelText: 'Your hole cards (2)',
                      hintText: 'HA, HK',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _communityController,
                    decoration: const InputDecoration(
                      labelText: 'Community cards (0–5, leave empty for pre-flop)',
                      hintText: 'HQ, HJ, HT',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _playersController,
                    decoration: const InputDecoration(
                      labelText: 'Number of players',
                      hintText: '2',
                    ),
                    keyboardType: TextInputType.number,
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _simulationsController,
                    decoration: const InputDecoration(
                      labelText: 'Monte Carlo simulations',
                      hintText: '10000',
                    ),
                    keyboardType: TextInputType.number,
                  ),
                  const SizedBox(height: 16),
                  FilledButton.icon(
                    onPressed: _loading ? null : _calculate,
                    icon: _loading
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.percent),
                    label: Text(_loading ? 'Calculating...' : 'Calculate'),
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
                child: Text(
                  _result!,
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                        color: Colors.green.shade900,
                        fontWeight: FontWeight.bold,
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
