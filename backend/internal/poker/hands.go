package poker

// HandRank represents the category of a poker hand (higher = better).
const (
	HighCardRank = iota
	PairRank
	TwoPairRank
	ThreeOfAKindRank
	StraightRank
	FlushRank
	FullHouseRank
	FourOfAKindRank
	StraightFlushRank
)

// HandRankName returns the human-readable name for a hand rank.
func HandRankName(r int) string {
	names := map[int]string{
		HighCardRank:      "High Card",
		PairRank:          "Pair",
		TwoPairRank:       "Two Pair",
		ThreeOfAKindRank:  "Three of a Kind",
		StraightRank:      "Straight",
		FlushRank:         "Flush",
		FullHouseRank:     "Full House",
		FourOfAKindRank:   "Four of a Kind",
		StraightFlushRank: "Straight Flush",
	}
	if n, ok := names[r]; ok {
		return n
	}
	return "Unknown"
}

// EvaluatedHand holds the result of evaluating 5 cards.
// Value is used for comparison: higher = better.
// Cards are the 5 cards that form the best hand (for display).
// TiebreakValues are used when hands have the same rank (e.g., pair of 10s vs pair of 9s).
type EvaluatedHand struct {
	Rank           int    `json:"rank"`
	RankName       string `json:"rank_name"`
	Value          uint64 `json:"value"`
	TiebreakValues []int  `json:"tiebreak_values,omitempty"`
	Cards          []Card `json:"cards"`
}

// Compare returns: positive if a > b, negative if a < b, 0 if equal.
func (a *EvaluatedHand) Compare(b *EvaluatedHand) int {
	if a.Value != b.Value {
		if a.Value > b.Value {
			return 1
		}
		return -1
	}
	// Same value - compare tiebreakers
	for i := 0; i < len(a.TiebreakValues) && i < len(b.TiebreakValues); i++ {
		if a.TiebreakValues[i] != b.TiebreakValues[i] {
			return a.TiebreakValues[i] - b.TiebreakValues[i]
		}
	}
	return 0
}
