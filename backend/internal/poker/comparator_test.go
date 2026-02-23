package poker

import (
	"testing"
)

func TestCompareHands_PairBeatsHighCard(t *testing.T) {
	// Player 1: Pair of Aces
	p1, _ := ParseCards([]string{"HA", "SA", "D7", "C4", "H3", "S2", "C9"})
	// Player 2: King high
	p2, _ := ParseCards([]string{"HK", "SQ", "D9", "C6", "H3", "S2", "C4"})

	h1, _ := EvaluateBestHand(p1)
	h2, _ := EvaluateBestHand(p2)

	result := CompareHands(h1, h2)
	if result != Player1Wins {
		t.Errorf("expected Player1Wins (pair beats high card), got %v", result)
	}
}

func TestCompareHands_StraightBeatsPair(t *testing.T) {
	// Player 1: Straight
	p1, _ := ParseCards([]string{"HT", "SJ", "DQ", "CK", "HA", "S2", "C3"})
	// Player 2: Pair of Aces
	p2, _ := ParseCards([]string{"HA", "SA", "D7", "C4", "H3", "S2", "C9"})

	h1, _ := EvaluateBestHand(p1)
	h2, _ := EvaluateBestHand(p2)

	result := CompareHands(h1, h2)
	if result != Player1Wins {
		t.Errorf("expected Player1Wins (straight beats pair), got %v", result)
	}
}

func TestCompareHands_HigherPairWins(t *testing.T) {
	// Player 1: Pair of Kings
	p1, _ := ParseCards([]string{"HK", "SK", "D7", "C4", "H3", "S2", "C9"})
	// Player 2: Pair of Queens
	p2, _ := ParseCards([]string{"HQ", "SQ", "D7", "C4", "H3", "S2", "C9"})

	h1, _ := EvaluateBestHand(p1)
	h2, _ := EvaluateBestHand(p2)

	result := CompareHands(h1, h2)
	if result != Player1Wins {
		t.Errorf("expected Player1Wins (higher pair wins), got %v", result)
	}
}

func TestCompareHands_KickerBreaksTie(t *testing.T) {
	// Both have pair of 10s, Player 1 has Ace kicker, Player 2 has King kicker
	p1, _ := ParseCards([]string{"HT", "ST", "DA", "C4", "H3", "S2", "C9"})
	p2, _ := ParseCards([]string{"DT", "CT", "SK", "H4", "D3", "C2", "S9"})

	h1, _ := EvaluateBestHand(p1)
	h2, _ := EvaluateBestHand(p2)

	result := CompareHands(h1, h2)
	if result != Player1Wins {
		t.Errorf("expected Player1Wins (Ace kicker beats King), got %v", result)
	}
}

func TestCompareHands_Tie(t *testing.T) {
	// Same 7 cards - both get same best hand
	cards, _ := ParseCards([]string{"HA", "SK", "DQ", "CJ", "HT", "S2", "C3"})
	h1, _ := EvaluateBestHand(cards)
	h2, _ := EvaluateBestHand(cards)

	result := CompareHands(h1, h2)
	if result != Tie {
		t.Errorf("expected Tie, got %v", result)
	}
}

func TestCompareHands_FullHouseVsTwoPair(t *testing.T) {
	// Player 1: Full house
	p1, _ := ParseCards([]string{"HK", "SK", "DK", "HT", "ST", "C2", "D3"})
	// Player 2: Two pair
	p2, _ := ParseCards([]string{"HQ", "SQ", "D8", "C8", "H3", "S2", "C4"})

	h1, _ := EvaluateBestHand(p1)
	h2, _ := EvaluateBestHand(p2)

	result := CompareHands(h1, h2)
	if result != Player1Wins {
		t.Errorf("expected Player1Wins (full house beats two pair), got %v", result)
	}
}
