package api

import (
	"encoding/json"
	"net/http"

	"poker-backend/internal/poker"
)

// EvaluateRequest is the request body for hand evaluation.
type EvaluateRequest struct {
	HoleCards      []string `json:"hole_cards"`
	CommunityCards []string `json:"community_cards"`
}

// EvaluateResponse is the response for hand evaluation.
type EvaluateResponse struct {
	BestHand   string   `json:"best_hand"`   // e.g., "Straight Flush"
	HandValue  uint64   `json:"hand_value"`  // numeric value for comparison
	BestCards  []string `json:"best_cards"`  // the 5 cards forming the hand
	Error      string   `json:"error,omitempty"`
}

// CompareRequest is the request body for hand comparison.
type CompareRequest struct {
	Player1HoleCards []string `json:"player1_hole_cards"`
	Player2HoleCards []string `json:"player2_hole_cards"`
	CommunityCards   []string `json:"community_cards"`
}

// CompareResponse is the response for hand comparison.
type CompareResponse struct {
	Player1Hand poker.EvaluatedHand `json:"player1_hand"`
	Player2Hand poker.EvaluatedHand `json:"player2_hand"`
	Winner      string              `json:"winner"` // "player1", "player2", or "tie"
	Error       string              `json:"error,omitempty"`
}

// ProbabilityRequest is the request body for Monte Carlo probability.
type ProbabilityRequest struct {
	HoleCards       []string `json:"hole_cards"`
	CommunityCards  []string `json:"community_cards"`
	NumPlayers      int      `json:"num_players"`
	NumSimulations  int      `json:"num_simulations"`
}

// ProbabilityResponse is the response for probability calculation.
type ProbabilityResponse struct {
	WinProbability float64 `json:"win_probability"`
	Error          string  `json:"error,omitempty"`
}

// EvaluateHand handles POST /evaluate
func EvaluateHand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, EvaluateResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	hole, err := poker.ParseCards(req.HoleCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, EvaluateResponse{Error: "invalid hole cards: " + err.Error()})
		return
	}
	community, err := poker.ParseCards(req.CommunityCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, EvaluateResponse{Error: "invalid community cards: " + err.Error()})
		return
	}

	if err := poker.ValidateEvaluationInput(hole, community); err != nil {
		respondJSON(w, http.StatusBadRequest, EvaluateResponse{Error: err.Error()})
		return
	}

	all := append(append([]poker.Card{}, hole...), community...)
	best, err := poker.EvaluateBestHand(all)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, EvaluateResponse{Error: err.Error()})
		return
	}

	cardsStr := make([]string, len(best.Cards))
	for i, c := range best.Cards {
		cardsStr[i] = c.String()
	}

	respondJSON(w, http.StatusOK, EvaluateResponse{
		BestHand:  poker.HandRankName(best.Rank),
		HandValue: best.Value,
		BestCards: cardsStr,
	})
}

// CompareHands handles POST /compare
func CompareHands(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	p1Hole, err := poker.ParseCards(req.Player1HoleCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: "invalid player1 hole cards: " + err.Error()})
		return
	}
	p2Hole, err := poker.ParseCards(req.Player2HoleCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: "invalid player2 hole cards: " + err.Error()})
		return
	}
	community, err := poker.ParseCards(req.CommunityCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: "invalid community cards: " + err.Error()})
		return
	}

	if len(p1Hole) != 2 || len(p2Hole) != 2 || len(community) != 5 {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: "expected 2 hole cards per player and 5 community cards"})
		return
	}

	p1Cards := append(append([]poker.Card{}, p1Hole...), community...)
	p2Cards := append(append([]poker.Card{}, p2Hole...), community...)

	h1, err := poker.EvaluateBestHand(p1Cards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: err.Error()})
		return
	}
	h2, err := poker.EvaluateBestHand(p2Cards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, CompareResponse{Error: err.Error()})
		return
	}

	result := poker.CompareHands(h1, h2)
	winner := "tie"
	switch result {
	case poker.Player1Wins:
		winner = "player1"
	case poker.Player2Wins:
		winner = "player2"
	}

	respondJSON(w, http.StatusOK, CompareResponse{
		Player1Hand: *h1,
		Player2Hand: *h2,
		Winner:      winner,
	})
}

// CalculateProbability handles POST /probability
func CalculateProbability(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ProbabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	hole, err := poker.ParseCards(req.HoleCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "invalid hole cards: " + err.Error()})
		return
	}
	community, err := poker.ParseCards(req.CommunityCards)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "invalid community cards: " + err.Error()})
		return
	}

	if len(hole) != 2 {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "expected exactly 2 hole cards"})
		return
	}
	if len(community) > 5 {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "community cards must be 0 to 5"})
		return
	}
	if req.NumPlayers < 2 {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "num_players must be at least 2"})
		return
	}
	if req.NumSimulations < 1 {
		respondJSON(w, http.StatusBadRequest, ProbabilityResponse{Error: "num_simulations must be at least 1"})
		return
	}

	prob := poker.SimulateWinProbability(hole, community, req.NumPlayers, req.NumSimulations)

	respondJSON(w, http.StatusOK, ProbabilityResponse{WinProbability: prob})
}

func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
