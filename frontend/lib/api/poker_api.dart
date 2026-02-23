import 'dart:convert';
import 'package:http/http.dart' as http;

/// API client for the poker backend.
/// Uses relative /api prefix when baseUrl is empty (for Ingress deployment).
class PokerApi {
  PokerApi({this.baseUrl = ''});

  final String baseUrl;

  String get _host {
    if (baseUrl.isEmpty) {
      return ''; // Same origin; backend at /api when behind Ingress
    }
    return baseUrl.replaceFirst(RegExp(r'/$'), '');
  }

  String get _base => baseUrl.isEmpty ? '/api' : _host;

  Future<EvaluateResponse> evaluate(EvaluateRequest req) async {
    final resp = await http.post(
      Uri.parse('$_base/evaluate'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode(req.toJson()),
    );
    final body = jsonDecode(resp.body) as Map<String, dynamic>;
    if (resp.statusCode != 200) {
      throw PokerApiException(body['error']?.toString() ?? 'Request failed');
    }
    return EvaluateResponse.fromJson(body);
  }

  Future<CompareResponse> compare(CompareRequest req) async {
    final resp = await http.post(
      Uri.parse('$_base/compare'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode(req.toJson()),
    );
    final body = jsonDecode(resp.body) as Map<String, dynamic>;
    if (resp.statusCode != 200) {
      throw PokerApiException(body['error']?.toString() ?? 'Request failed');
    }
    return CompareResponse.fromJson(body);
  }

  Future<ProbabilityResponse> probability(ProbabilityRequest req) async {
    final resp = await http.post(
      Uri.parse('$_base/probability'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode(req.toJson()),
    );
    final body = jsonDecode(resp.body) as Map<String, dynamic>;
    if (resp.statusCode != 200) {
      throw PokerApiException(body['error']?.toString() ?? 'Request failed');
    }
    return ProbabilityResponse.fromJson(body);
  }
}

class PokerApiException implements Exception {
  PokerApiException(this.message);
  final String message;
}

class EvaluateRequest {
  EvaluateRequest({required this.holeCards, required this.communityCards});
  final List<String> holeCards;
  final List<String> communityCards;

  Map<String, dynamic> toJson() => {
        'hole_cards': holeCards,
        'community_cards': communityCards,
      };
}

class EvaluateResponse {
  EvaluateResponse({
    required this.bestHand,
    required this.handValue,
    required this.bestCards,
    this.error,
  });
  final String bestHand;
  final int handValue;
  final List<String> bestCards;
  final String? error;

  factory EvaluateResponse.fromJson(Map<String, dynamic> json) {
    return EvaluateResponse(
      bestHand: json['best_hand'] as String? ?? '',
      handValue: (json['hand_value'] as num?)?.toInt() ?? 0,
      bestCards: (json['best_cards'] as List<dynamic>?)
              ?.map((e) => e.toString())
              .toList() ??
          [],
      error: json['error'] as String?,
    );
  }
}

class CompareRequest {
  CompareRequest({
    required this.player1HoleCards,
    required this.player2HoleCards,
    required this.communityCards,
  });
  final List<String> player1HoleCards;
  final List<String> player2HoleCards;
  final List<String> communityCards;

  Map<String, dynamic> toJson() => {
        'player1_hole_cards': player1HoleCards,
        'player2_hole_cards': player2HoleCards,
        'community_cards': communityCards,
      };
}

class CompareResponse {
  CompareResponse({
    required this.player1Hand,
    required this.player2Hand,
    required this.winner,
    this.error,
  });
  final Map<String, dynamic> player1Hand;
  final Map<String, dynamic> player2Hand;
  final String winner;
  final String? error;

  factory CompareResponse.fromJson(Map<String, dynamic> json) {
    return CompareResponse(
      player1Hand:
          (json['player1_hand'] as Map<String, dynamic>?) ?? {},
      player2Hand:
          (json['player2_hand'] as Map<String, dynamic>?) ?? {},
      winner: json['winner'] as String? ?? 'tie',
      error: json['error'] as String?,
    );
  }
}

class ProbabilityRequest {
  ProbabilityRequest({
    required this.holeCards,
    required this.communityCards,
    required this.numPlayers,
    required this.numSimulations,
  });
  final List<String> holeCards;
  final List<String> communityCards;
  final int numPlayers;
  final int numSimulations;

  Map<String, dynamic> toJson() => {
        'hole_cards': holeCards,
        'community_cards': communityCards,
        'num_players': numPlayers,
        'num_simulations': numSimulations,
      };
}

class ProbabilityResponse {
  ProbabilityResponse({required this.winProbability, this.error});
  final double winProbability;
  final String? error;

  factory ProbabilityResponse.fromJson(Map<String, dynamic> json) {
    return ProbabilityResponse(
      winProbability: (json['win_probability'] as num?)?.toDouble() ?? 0,
      error: json['error'] as String?,
    );
  }
}
