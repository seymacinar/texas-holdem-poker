import 'package:flutter/material.dart';
import '../api/poker_api.dart';

class EvaluateScreen extends StatefulWidget {
  const EvaluateScreen({super.key, required this.api});

  final PokerApi api;

  @override
  State<EvaluateScreen> createState() => _EvaluateScreenState();
}

class _EvaluateScreenState extends State<EvaluateScreen> {
  final _holeController = TextEditingController(text: 'HA, SA');
  final _communityController =
      TextEditingController(text: 'HK, SQ, DJ, CT, C9');
  String? _result;
  String? _error;
  bool _loading = false;

  @override
  void dispose() {
    _holeController.dispose();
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

  Future<void> _evaluate() async {
    setState(() {
      _error = null;
      _result = null;
      _loading = true;
    });

    try {
      final hole = _parseCards(_holeController.text);
      final community = _parseCards(_communityController.text);

      if (hole.length != 2) {
        throw PokerApiException('Enter exactly 2 hole cards (e.g. HA, SA)');
      }
      if (community.length != 5) {
        throw PokerApiException('Enter exactly 5 community cards');
      }

      final resp = await widget.api.evaluate(
        EvaluateRequest(holeCards: hole, communityCards: community),
      );

      setState(() {
        _result =
            'Best hand: ${resp.bestHand}\nHand value: ${resp.handValue}\nCards: ${resp.bestCards.join(", ")}';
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
                    'Hand Evaluation',
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                  const SizedBox(height: 8),
                  const Text(
                    'Card format: Suit+Rank (e.g. HA=Ace of Hearts, S7=7 of Spades, CT=10 of Clubs)',
                    style: TextStyle(color: Colors.grey, fontSize: 12),
                  ),
                  const SizedBox(height: 16),
                  TextField(
                    controller: _holeController,
                    decoration: const InputDecoration(
                      labelText: 'Hole cards (2)',
                      hintText: 'HA, SA',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _communityController,
                    decoration: const InputDecoration(
                      labelText: 'Community cards (5)',
                      hintText: 'HK, SQ, DJ, CT, C9',
                    ),
                  ),
                  const SizedBox(height: 16),
                  FilledButton.icon(
                    onPressed: _loading ? null : _evaluate,
                    icon: _loading
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.assessment),
                    label: Text(_loading ? 'Evaluating...' : 'Evaluate'),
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
