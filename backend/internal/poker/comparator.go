package poker

// CompareResult indicates the outcome of comparing two hands.
type CompareResult int

const (
	Player1Wins CompareResult = iota + 1
	Player2Wins
	Tie
)

// CompareHands compares two evaluated hands and returns the winner (or tie).
func CompareHands(a, b *EvaluatedHand) CompareResult {
	cmp := a.Compare(b)
	switch {
	case cmp > 0:
		return Player1Wins
	case cmp < 0:
		return Player2Wins
	default:
		return Tie
	}
}
