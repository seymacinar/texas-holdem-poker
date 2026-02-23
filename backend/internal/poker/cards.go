package poker

import (
	"errors"
	"fmt"
)

// Card represents a single playing card.
// Format: exactly 2 characters - suit + rank (e.g., "HA"=Ace of Hearts, "S7"=7 of Spades, "CT"=10 of Clubs)
// Ranks: 2-9, T, J, Q, K, A
// Suits: H (Hearts), S (Spades), C (Clubs), D (Diamonds)
type Card struct {
	Rank rune
	Suit rune
}

// ParseCard parses a 2-character card string into a Card.
// Format: Suit + Rank (e.g., "HA" = Ace of Hearts, "S7" = 7 of Spades, "CT" = 10 of Clubs).
// Returns error if format is invalid.
func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("card must be exactly 2 characters, got %d", len(s))
	}
	suit := rune(s[0])
	rank := rune(s[1])

	// Validate suit
	validSuits := map[rune]bool{'H': true, 'S': true, 'C': true, 'D': true}
	if !validSuits[suit] {
		return Card{}, fmt.Errorf("invalid suit: %c", suit)
	}

	// Validate rank
	validRanks := map[rune]bool{
		'2': true, '3': true, '4': true, '5': true, '6': true,
		'7': true, '8': true, '9': true, 'T': true, 'J': true,
		'Q': true, 'K': true, 'A': true,
	}
	if !validRanks[rank] {
		return Card{}, fmt.Errorf("invalid rank: %c", rank)
	}

	return Card{Rank: rank, Suit: suit}, nil
}

// ParseCards parses multiple card strings. Returns error on first invalid card.
func ParseCards(strs []string) ([]Card, error) {
	cards := make([]Card, 0, len(strs))
	seen := make(map[string]bool)

	for _, s := range strs {
		card, err := ParseCard(s)
		if err != nil {
			return nil, err
		}
		key := card.String()
		if seen[key] {
			return nil, fmt.Errorf("duplicate card: %s", s)
		}
		seen[key] = true
		cards = append(cards, card)
	}
	return cards, nil
}

// RankValue returns the numeric value for comparison (2=2, ..., T=10, J=11, Q=12, K=13, A=14).
func (c Card) RankValue() int {
	switch c.Rank {
	case '2':
		return 2
	case '3':
		return 3
	case '4':
		return 4
	case '5':
		return 5
	case '6':
		return 6
	case '7':
		return 7
	case '8':
		return 8
	case '9':
		return 9
	case 'T':
		return 10
	case 'J':
		return 11
	case 'Q':
		return 12
	case 'K':
		return 13
	case 'A':
		return 14
	default:
		return 0
	}
}

// String returns the card as a 2-character string.
func (c Card) String() string {
	return fmt.Sprintf("%c%c", c.Suit, c.Rank)
}

// ValidateHandSize ensures we have exactly 2 hole cards and 5 community cards for evaluation.
func ValidateEvaluationInput(hole []Card, community []Card) error {
	if len(hole) != 2 {
		return fmt.Errorf("expected 2 hole cards, got %d", len(hole))
	}
	if len(community) != 5 {
		return fmt.Errorf("expected 5 community cards, got %d", len(community))
	}
	return nil
}

// Deck represents a standard 52-card deck.
func NewDeck() []Card {
	ranks := []rune{'2', '3', '4', '5', '6', '7', '8', '9', 'T', 'J', 'Q', 'K', 'A'}
	suits := []rune{'H', 'S', 'C', 'D'}
	deck := make([]Card, 0, 52)
	for _, r := range ranks {
		for _, s := range suits {
			deck = append(deck, Card{Rank: r, Suit: s})
		}
	}
	return deck
}

// RemoveCards returns a new deck with the given cards removed.
func RemoveCards(deck []Card, toRemove []Card) []Card {
	removeSet := make(map[string]bool)
	for _, c := range toRemove {
		removeSet[c.String()] = true
	}
	result := make([]Card, 0)
	for _, c := range deck {
		if !removeSet[c.String()] {
			result = append(result, c)
		}
	}
	return result
}

var ErrInvalidCard = errors.New("invalid card format")
