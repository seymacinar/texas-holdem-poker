package poker

import (
	"testing"
)

func TestParseCard(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"HA", true},   // Ace of Hearts
		{"S7", true},   // 7 of Spades
		{"CT", true},   // 10 of Clubs
		{"D2", true},   // 2 of Diamonds
		{"T", false},
		{"HAS", false},
		{"XX", false},
		{"1H", false},
	}
	for _, tt := range tests {
		_, err := ParseCard(tt.input)
		if tt.valid && err != nil {
			t.Errorf("ParseCard(%q) unexpected error: %v", tt.input, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("ParseCard(%q) expected error, got nil", tt.input)
		}
	}
}

func TestCardRankValue(t *testing.T) {
	c, _ := ParseCard("HA") // Ace of Hearts
	if c.RankValue() != 14 {
		t.Errorf("Ace should be 14, got %d", c.RankValue())
	}
	c, _ = ParseCard("H2") // 2 of Hearts
	if c.RankValue() != 2 {
		t.Errorf("2 should be 2, got %d", c.RankValue())
	}
	c, _ = ParseCard("HT") // 10 of Hearts
	if c.RankValue() != 10 {
		t.Errorf("Ten should be 10, got %d", c.RankValue())
	}
}
