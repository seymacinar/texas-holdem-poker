package poker

import (
	"errors"
	"sort"
)

// ErrInvalidInput indicates invalid input (wrong card count, duplicates, etc.).
var ErrInvalidInput = errors.New("invalid input for hand evaluation")

// EvaluateBestHand evaluates all 21 possible 5-card combinations from 7 cards
// and returns the best hand. Input must be exactly 7 cards.
func EvaluateBestHand(cards []Card) (*EvaluatedHand, error) {
	if len(cards) != 7 {
		return nil, ErrInvalidInput
	}
	// Check for duplicates
	seen := make(map[string]bool)
	for _, c := range cards {
		key := c.String()
		if seen[key] {
			return nil, ErrInvalidInput
		}
		seen[key] = true
	}

	indices := choose5From7()
	var best *EvaluatedHand

	for _, idx := range indices {
		five := make([]Card, 5)
		for i, j := range idx {
			five[i] = cards[j]
		}
		h := evaluate5(five)
		if best == nil || h.Compare(best) > 0 {
			best = h
		}
	}
	return best, nil
}

// choose5From7 returns all C(7,5)=21 combinations of indices.
func choose5From7() [][]int {
	var result [][]int
	var gen func(start, n int, cur []int)
	gen = func(start, n int, cur []int) {
		if n == 0 {
			r := make([]int, 5)
			copy(r, cur)
			result = append(result, r)
			return
		}
		for i := start; i <= 7-n; i++ {
			gen(i+1, n-1, append(cur, i))
		}
	}
	gen(0, 5, nil)
	return result
}

// evaluate5 evaluates exactly 5 cards and returns the hand.
func evaluate5(cards []Card) *EvaluatedHand {
	// Sort by rank value descending for easier processing
	sorted := make([]Card, 5)
	copy(sorted, cards)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].RankValue() > sorted[j].RankValue()
	})

	rankCounts := countRanks(sorted)
	suitCounts := countSuits(sorted)
	isFlush := len(suitCounts) == 1
	rankValues := sortedRankValues(sorted)

	// Straight flush
	if isFlush {
		if straightHigh := straightHighCard(sorted); straightHigh > 0 {
			v := encodeValue(StraightFlushRank, []int{straightHigh}, nil)
			return &EvaluatedHand{Rank: StraightFlushRank, RankName: HandRankName(StraightFlushRank), Value: v, Cards: sorted}
		}
	}

	// Four of a kind
	if len(rankCounts) > 0 && rankCounts[0].count == 4 {
		quad := rankCounts[0].rank
		kicker := getKickersExcluding(rankValues, []int{quad, quad, quad, quad})
		v := encodeValue(FourOfAKindRank, []int{quad}, kicker)
		return &EvaluatedHand{Rank: FourOfAKindRank, RankName: HandRankName(FourOfAKindRank), Value: v, Cards: sorted}
	}

	// Full house
	if len(rankCounts) >= 2 && rankCounts[0].count == 3 && rankCounts[1].count >= 2 {
		trip := rankCounts[0].rank
		pair := rankCounts[1].rank
		v := encodeValue(FullHouseRank, []int{trip, pair}, nil)
		return &EvaluatedHand{Rank: FullHouseRank, RankName: HandRankName(FullHouseRank), Value: v, Cards: sorted}
	}

	// Flush
	if isFlush {
		v := encodeValue(FlushRank, rankValues[:5], nil)
		return &EvaluatedHand{Rank: FlushRank, RankName: HandRankName(FlushRank), Value: v, Cards: sorted}
	}

	// Straight
	if straightHigh := straightHighCard(sorted); straightHigh > 0 {
		v := encodeValue(StraightRank, []int{straightHigh}, nil)
		return &EvaluatedHand{Rank: StraightRank, RankName: HandRankName(StraightRank), Value: v, Cards: sorted}
	}

	// Three of a kind
	if len(rankCounts) > 0 && rankCounts[0].count == 3 {
		trip := rankCounts[0].rank
		kicker := getKickersExcluding(rankValues, []int{trip, trip, trip})
		v := encodeValue(ThreeOfAKindRank, append([]int{trip}, kicker...), nil)
		return &EvaluatedHand{Rank: ThreeOfAKindRank, RankName: HandRankName(ThreeOfAKindRank), Value: v, Cards: sorted}
	}

	// Two pair
	if len(rankCounts) >= 2 && rankCounts[0].count == 2 && rankCounts[1].count == 2 {
		high := rankCounts[0].rank
		low := rankCounts[1].rank
		kicker := getKickersExcluding(rankValues, []int{high, high, low, low})
		v := encodeValue(TwoPairRank, append([]int{high, low}, kicker...), nil)
		return &EvaluatedHand{Rank: TwoPairRank, RankName: HandRankName(TwoPairRank), Value: v, Cards: sorted}
	}

	// Pair
	if len(rankCounts) > 0 && rankCounts[0].count == 2 {
		pair := rankCounts[0].rank
		kicker := getKickersExcluding(rankValues, []int{pair, pair})
		v := encodeValue(PairRank, append([]int{pair}, kicker...), nil)
		return &EvaluatedHand{Rank: PairRank, RankName: HandRankName(PairRank), Value: v, Cards: sorted}
	}

	// High card
	v := encodeValue(HighCardRank, rankValues[:5], nil)
	return &EvaluatedHand{Rank: HighCardRank, RankName: HandRankName(HighCardRank), Value: v, Cards: sorted}
}

type rankCount struct {
	rank  int
	count int
}

func countRanks(cards []Card) []rankCount {
	m := make(map[int]int)
	for _, c := range cards {
		m[c.RankValue()]++
	}
	var rc []rankCount
	for r, c := range m {
		rc = append(rc, rankCount{rank: r, count: c})
	}
	sort.Slice(rc, func(i, j int) bool {
		if rc[i].count != rc[j].count {
			return rc[i].count > rc[j].count
		}
		return rc[i].rank > rc[j].rank
	})
	return rc
}

func countSuits(cards []Card) map[rune]int {
	m := make(map[rune]int)
	for _, c := range cards {
		m[c.Suit]++
	}
	return m
}

func sortedRankValues(cards []Card) []int {
	vals := make([]int, len(cards))
	for i, c := range cards {
		vals[i] = c.RankValue()
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] > vals[j] })
	return vals
}

// straightHighCard returns the high card of a straight, or 0 if no straight.
// Handles wheel (A-2-3-4-5) where 5 is the "high" for comparison.
func straightHighCard(cards []Card) int {
	vals := make([]int, len(cards))
	for i, c := range cards {
		vals[i] = c.RankValue()
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] > vals[j] })

	// Deduplicate while preserving order
	seen := make(map[int]bool)
	unique := make([]int, 0, 5)
	for _, v := range vals {
		if !seen[v] {
			seen[v] = true
			unique = append(unique, v)
		}
	}

	// Check for regular straight (need 5 distinct consecutive)
	for i := 0; i <= len(unique)-5; i++ {
		if isConsecutive(unique[i : i+5]) {
			return unique[i]
		}
	}

	// Check wheel A-2-3-4-5 (Ace plays low) - need exactly 5 distinct ranks
	wheelSet := map[int]bool{14: true, 5: true, 4: true, 3: true, 2: true}
	if len(unique) != 5 {
		return 0
	}
	for _, v := range unique {
		if !wheelSet[v] {
			return 0
		}
	}
	return 5 // Wheel's high card is 5 (A plays low)
}

func isConsecutive(vals []int) bool {
	for i := 1; i < len(vals); i++ {
		if vals[i-1]-vals[i] != 1 {
			return false
		}
	}
	return true
}

func getKickersExcluding(rankValues []int, exclude []int) []int {
	excl := make(map[int]int)
	for _, e := range exclude {
		excl[e]++
	}
	var kickers []int
	for _, r := range rankValues {
		if excl[r] > 0 {
			excl[r]--
			continue
		}
		kickers = append(kickers, r)
	}
	return kickers
}

// encodeValue creates a uint64 for hand comparison.
// Format: [4 bits rank][5*4 bits = 20 bits for up to 5 values]
// We pack: rank in high 4 bits, then values (each 4 bits, 2-14 fits).
func encodeValue(handRank int, primary []int, kickers []int) uint64 {
	all := append([]int{handRank}, primary...)
	all = append(all, kickers...)
	var v uint64
	// Always pack 6 nibbles so hand rank dominates (higher rank = higher value)
	for i := 0; i < 6; i++ {
		val := 0
		if i < len(all) {
			val = all[i]
		}
		if val > 15 {
			val = 15 // Cap at 15 for 4 bits
		}
		v = (v << 4) | uint64(val)
	}
	return v
}
