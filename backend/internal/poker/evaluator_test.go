package poker

import (
	"testing"
)

func TestEvaluateBestHand_StraightFlush(t *testing.T) {
	// Royal flush: HT HJ HQ HK HA (Hearts T J Q K A)
	cards, _ := ParseCards([]string{"HT", "HJ", "HQ", "HK", "HA", "S2", "C3"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != StraightFlushRank {
		// Debug: try evaluate5 on first 5 cards
		five := []Card{cards[0], cards[1], cards[2], cards[3], cards[4]}
		h5 := evaluate5(five)
		t.Errorf("expected Straight Flush, got %s (eval of first 5: %s)", HandRankName(best.Rank), HandRankName(h5.Rank))
	}
}

func TestEvaluateBestHand_FourOfAKind(t *testing.T) {
	// Four aces: HA SA DA CA + HK kicker
	cards, _ := ParseCards([]string{"HA", "SA", "DA", "CA", "HK", "S2", "C3"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != FourOfAKindRank {
		t.Errorf("expected Four of a Kind, got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_FullHouse(t *testing.T) {
	// Kings full of tens
	cards, _ := ParseCards([]string{"HK", "SK", "DK", "HT", "ST", "C2", "D3"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != FullHouseRank {
		t.Errorf("expected Full House, got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_Flush(t *testing.T) {
	cards, _ := ParseCards([]string{"H2", "H5", "H9", "HJ", "HK", "S3", "C7"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != FlushRank {
		t.Errorf("expected Flush, got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_Straight(t *testing.T) {
	// Broadway: T J Q K A
	cards, _ := ParseCards([]string{"HT", "SJ", "DQ", "CK", "HA", "S2", "C3"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != StraightRank {
		t.Errorf("expected Straight, got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_Wheel(t *testing.T) {
	// Wheel: A-2-3-4-5
	cards, _ := ParseCards([]string{"HA", "S2", "D3", "C4", "H5", "S7", "C9"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != StraightRank {
		t.Errorf("expected Straight (wheel), got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_ThreeOfAKind(t *testing.T) {
	cards, _ := ParseCards([]string{"H7", "S7", "D7", "C2", "H9", "S3", "C4"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != ThreeOfAKindRank {
		t.Errorf("expected Three of a Kind, got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_TwoPair(t *testing.T) {
	cards, _ := ParseCards([]string{"HK", "SK", "D8", "C8", "H3", "S2", "C4"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != TwoPairRank {
		t.Errorf("expected Two Pair, got %s", HandRankName(best.Rank))
	}
}
	// Cards: A,A,7,4,3,2,9 - best should be pair of Aces, not straight
	indices := choose5From7()
	for _, idx := range indices {
		five := make([]Card, 5)
		for j, k := range idx {
			five[j] = cards[k]
		}
		h := evaluate5(five)
		if h.Rank == StraightRank {
			var names []string
			for _, c := range five {
				names = append(names, c.String())
			}
			t.Logf("Found straight from: %v", names)
		}
	}

func TestEvaluateBestHand_Pair(t *testing.T) {
	cards, _ := ParseCards([]string{"HA", "SA", "D7", "C4", "H3", "S2", "C9"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != PairRank {
		t.Errorf("expected Pair, got %s", HandRankName(best.Rank))
	}
}

func TestEvaluateBestHand_HighCard(t *testing.T) {
	cards, _ := ParseCards([]string{"HA", "SK", "D9", "C6", "H3", "S2", "C4"})
	best, err := EvaluateBestHand(cards)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best.Rank != HighCardRank {
		t.Errorf("expected High Card, got %s", HandRankName(best.Rank))
	}
}

func TestChoose5From7(t *testing.T) {
	idx := choose5From7()
	if len(idx) != 21 {
		t.Fatalf("expected 21 combinations, got %d", len(idx))
	}
	// Check that [0,1,2,3,4] is included
	found := false
	for _, c := range idx {
		if c[0] == 0 && c[1] == 1 && c[2] == 2 && c[3] == 3 && c[4] == 4 {
			found = true
			break
		}
	}
	if !found {
		t.Error("combination [0,1,2,3,4] not found")
func TestEvaluateBestHand_DebugCombos(t *testing.T) {
	cards, _ := ParseCards([]string{"HT", "HJ", "HQ", "HK", "HA", "S2", "C3"})
	indices := choose5From7()
	for i, idx := range indices {
		five := make([]Card, 5)
		for j, k := range idx {
			five[j] = cards[k]
		}
		h := evaluate5(five)
		if h.Rank == StraightFlushRank {
			t.Logf("Combo %d indices %v gives Straight Flush value=%d", i, idx, h.Value)
		}
	}
	best, _ := EvaluateBestHand(cards)
	t.Logf("Best hand rank=%d value=%d", best.Rank, best.Value)
}

	}
}

func TestEvaluate5_StraightFlush(t *testing.T) {
	// Direct test of 5 cards
	five, _ := ParseCards([]string{"HT", "HJ", "HQ", "HK", "HA"})
	h := evaluate5(five)
	if h.Rank != StraightFlushRank {
		t.Errorf("evaluate5(5 hearts T-A) expected Straight Flush, got %s", HandRankName(h.Rank))
	}
}

func TestEvaluateBestHand_InvalidInput(t *testing.T) {
	_, err := EvaluateBestHand([]Card{{Rank: '2', Suit: 'H'}}) // H2 format
	if err != ErrInvalidInput {
		t.Errorf("expected ErrInvalidInput for wrong card count, got %v", err)
	}
}
