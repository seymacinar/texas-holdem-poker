import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../api/poker_api.dart';
import 'evaluate_screen.dart';
import 'compare_screen.dart';
import 'probability_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  late PokerApi api;

  @override
  void initState() {
    super.initState();
    api = PokerApi(baseUrl: 'http://localhost:8081');
  }

  @override
  Widget build(BuildContext context) {
    return DefaultTabController(
      length: 3,
      child: Scaffold(
        appBar: AppBar(
          title: const Text(
            'Texas Hold\'em Poker',
            style: TextStyle(fontWeight: FontWeight.bold),
          ),
          bottom: const TabBar(
            tabs: [
              Tab(text: 'Evaluate Hand', icon: Icon(Icons.assessment)),
              Tab(text: 'Compare Hands', icon: Icon(Icons.compare_arrows)),
              Tab(text: 'Win Probability', icon: Icon(Icons.percent)),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            EvaluateScreen(api: api),
            CompareScreen(api: api),
            ProbabilityScreen(api: api),
          ],
        ),
      ),
    );
  }
}
