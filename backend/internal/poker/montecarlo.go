package poker

import (
	"math/rand"
	"time"
)

// SimulateWinProbability runs Monte Carlo simulations to estimate the probability
// of the given player winning.
// - holeCards: player's 2 hole cards
// - communityCards: 0 to 5 community cards already dealt
// - numPlayers: total number of players (including this one)
// - numSimulations: number of Monte Carlo iterations
func SimulateWinProbability(holeCards []Card, communityCards []Card, numPlayers, numSimulations int) float64 {
	if numSimulations <= 0 || numPlayers < 2 {
		return 0
	}
	if len(holeCards) != 2 {
		return 0
	}
	if len(communityCards) > 5 {
		return 0
	}

	// Build set of already-dealt cards
	used := make(map[string]bool)
	for _, c := range holeCards {
		used[c.String()] = true
	}
	for _, c := range communityCards {
		used[c.String()] = true
	}

	// Cards needed: 5 - len(communityCards) community + 2*(numPlayers-1) opponent hole cards
	cardsNeeded := (5 - len(communityCards)) + 2*(numPlayers-1)
	if cardsNeeded > 52-len(used) {
		return 0
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	wins := 0
	ties := 0

	for i := 0; i < numSimulations; i++ {
		result := runOneSimulation(holeCards, communityCards, numPlayers, used, rng)
		if result == 1 {
			wins++
		} else if result == 0 {
			ties++
		}
	}

	// Probability of winning (ties typically count as half win in poker, but assignment says "winning")
	// We count only outright wins; optionally ties could be split.
	return float64(wins) / float64(numSimulations)
}

// runOneSimulation runs one Monte Carlo trial.
// Returns: 1 if player wins, 0 if tie, -1 if loss.
func runOneSimulation(holeCards []Card, communityCards []Card, numPlayers int, used map[string]bool, rng *rand.Rand) int {
	// Build deck minus used cards
	deck := NewDeck()
	remaining := make([]Card, 0, 52)
	for _, c := range deck {
		if !used[c.String()] {
			remaining = append(remaining, c)
		}
	}

	// Shuffle
	shuffle(remaining, rng)

	// Complete community cards
	community := make([]Card, len(communityCards))
	copy(community, communityCards)
	idx := 0
	for len(community) < 5 {
		community = append(community, remaining[idx])
		idx++
	}

	// Deal opponent hole cards: 2 cards per opponent
	opponentHands := make([][]Card, numPlayers-1)
	for i := 0; i < numPlayers-1; i++ {
		opponentHands[i] = []Card{remaining[idx], remaining[idx+1]}
		idx += 2
	}

	// Evaluate all hands
	playerCards := append(append([]Card{}, holeCards...), community...)
	playerBest, _ := EvaluateBestHand(playerCards)

	bestOther := (*EvaluatedHand)(nil)
	for _, oh := range opponentHands {
		oppCards := append(append([]Card{}, oh...), community...)
		oppBest, _ := EvaluateBestHand(oppCards)
		if bestOther == nil || oppBest.Compare(bestOther) > 0 {
			bestOther = oppBest
		}
	}

	cmp := playerBest.Compare(bestOther)
	if cmp > 0 {
		return 1
	}
	if cmp < 0 {
		return -1
	}
	return 0
}

func shuffle(cards []Card, rng *rand.Rand) {
	for i := len(cards) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		cards[i], cards[j] = cards[j], cards[i]
	}
}
