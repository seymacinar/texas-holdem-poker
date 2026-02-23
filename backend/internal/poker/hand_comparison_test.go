package poker

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// TestHandComparisonFromExcel runs hand comparison tests from the professor-provided
// Excel file: docs/Texas_HoldEm_Hand_Comparison_Test_Cases.xlsx
//
// Excel structure (Sheet1):
//   A: Hand category (High Card, One Pair, etc.) - for reference
//   B: Community cards (5 cards, space-separated)
//   C: Player 1 hole cards (2 cards)
//   D: Player 1 best 5-card hand - for reference
//   E: Player 2 hole cards (2 cards)
//   F: Player 2 best 5-card hand - for reference
//   G: Expected result ("hand 1 > hand 2", "hand 2 > hand 1", or "hand 1 = hand 2")
//
// Assumptions:
// - Card format is Suit+Rank (e.g. SK, CA, D6, H4) - matches our format
// - Rows with empty B,C,E (e.g. "permutation" rows) reuse the previous row's community and hole cards
// - Empty rows (e.g. row 8) are skipped
// - Non-breaking spaces (\u00a0) in card strings are normalized to regular spaces
func TestHandComparisonFromExcel(t *testing.T) {
	// Excel is at Poker/docs/; go test runs with cwd = package dir (backend/internal/poker)
	excelPath := filepath.Join("..", "..", "..", "docs", "Texas HoldEm Hand comparison test cases.xlsx")
	f, err := excelize.OpenFile(excelPath)
	if err != nil {
		t.Fatalf("cannot open Excel file %q: %v", excelPath, err)
	}
	defer f.Close()

	testCases, err := loadExcelTestCases(f)
	if err != nil {
		t.Fatalf("cannot load test cases: %v", err)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			p1Cards, err := ParseCards(append(tc.p1Hole, tc.community...))
			if err != nil {
				t.Skipf("row %d: invalid player 1 cards (Excel data issue): %v", tc.row, err)
			}
			p2Cards, err := ParseCards(append(tc.p2Hole, tc.community...))
			if err != nil {
				t.Skipf("row %d: invalid player 2 cards (Excel data issue): %v", tc.row, err)
			}

			h1, err := EvaluateBestHand(p1Cards)
			if err != nil {
				t.Fatalf("row %d: evaluate player 1: %v", tc.row, err)
			}
			h2, err := EvaluateBestHand(p2Cards)
			if err != nil {
				t.Fatalf("row %d: evaluate player 2: %v", tc.row, err)
			}

			result := CompareHands(h1, h2)
			if result != tc.expected {
				t.Errorf("row %d: expected %v, got %v (category: %s, P1 hole: %v, P2 hole: %v)",
					tc.row, tc.expected, result, tc.category, tc.p1Hole, tc.p2Hole)
			}
		})
	}
}

type excelTestCase struct {
	row      int
	name     string
	category string
	community []string
	p1Hole   []string
	p2Hole   []string
	expected CompareResult
}

func loadExcelTestCases(f *excelize.File) ([]excelTestCase, error) {
	rows, err := f.GetRows("Sheet1")
	if err != nil {
		return nil, err
	}

	var cases []excelTestCase
	var lastCommunity []string
	var lastP1Hole []string
	var lastP2Hole []string

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 7 {
			continue
		}

		// Normalize non-breaking spaces and split cards
		community := parseCardList(getCell(row, 1))
		p1Hole := parseCardList(getCell(row, 2))
		p2Hole := parseCardList(getCell(row, 4))
		resultStr := strings.TrimSpace(getCell(row, 6))

		if resultStr == "" {
			continue
		}

		// Carry forward from previous row when community/hole cards are empty
		if len(community) == 5 {
			lastCommunity = community
		}
		if len(p1Hole) == 2 {
			lastP1Hole = p1Hole
		}
		if len(p2Hole) == 2 {
			lastP2Hole = p2Hole
		}

		if len(lastCommunity) != 5 || len(lastP1Hole) != 2 || len(lastP2Hole) != 2 {
			continue
		}

		expected, ok := parseResult(resultStr)
		if !ok {
			continue
		}

		category := strings.TrimSpace(getCell(row, 0))
		if category == "" {
			category = "Unknown"
		}

		name := formatTestCaseName(i+1, category, lastP1Hole, lastP2Hole, expected)

		cases = append(cases, excelTestCase{
			row:      i + 1,
			name:     name,
			category: category,
			community: lastCommunity,
			p1Hole:   lastP1Hole,
			p2Hole:   lastP2Hole,
			expected: expected,
		})
	}

	return cases, nil
}

func getCell(row []string, col int) string {
	if col < len(row) {
		return row[col]
	}
	return ""
}

func parseCardList(s string) []string {
	// Replace non-breaking space (U+00A0) and normalize
	s = strings.ReplaceAll(s, "\u00a0", " ")
	parts := strings.Fields(s)
	var cards []string
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToUpper(p))
		if len(p) == 2 {
			cards = append(cards, p)
		}
	}
	return cards
}

func parseResult(s string) (CompareResult, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case strings.Contains(s, "hand 1 > hand 2"):
		return Player1Wins, true
	case strings.Contains(s, "hand 2 > hand 1"):
		return Player2Wins, true
	case strings.Contains(s, "hand 1 = hand 2"):
		return Tie, true
	default:
		return 0, false
	}
}

func formatTestCaseName(row int, category string, p1, p2 []string, result CompareResult) string {
	resultStr := "Tie"
	switch result {
	case Player1Wins:
		resultStr = "P1wins"
	case Player2Wins:
		resultStr = "P2wins"
	}
	return fmt.Sprintf("Row%d_%s_%v_vs_%v_%s", row, category, p1, p2, resultStr)
}
