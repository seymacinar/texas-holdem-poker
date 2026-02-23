import 'package:flutter/material.dart';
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
    // localhost/127.0.0.1 = local dev, backend on 8081
    // GKE / other hosts = use /api (nginx proxies to backend)
    final host = Uri.base.host;
    final isLocal = host == 'localhost' || host == '127.0.0.1';
    api = PokerApi(baseUrl: isLocal ? 'http://localhost:8081' : '');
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
