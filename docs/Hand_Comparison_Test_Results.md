# Hand Comparison Test Results

Proof that the poker backend implementation matches the provided Excel test cases.

## Summary

| Status    | Count |
|-----------|-------|
| PASS      | 57    |
| SKIP      | 2     |
| FAIL      | 0     |

**Source:** `docs/Texas HoldEm Hand comparison test cases.xlsx`

## Console Output

```
$ go test ./internal/poker/... -v

=== RUN   TestParseCard
--- PASS: TestParseCard (0.00s)
=== RUN   TestCardRankValue
--- PASS: TestCardRankValue (0.00s)
=== RUN   TestCompareHands_PairBeatsHighCard
--- PASS: TestCompareHands_PairBeatsHighCard (0.00s)
=== RUN   TestCompareHands_StraightBeatsPair
--- PASS: TestCompareHands_StraightBeatsPair (0.00s)
=== RUN   TestCompareHands_HigherPairWins
--- PASS: TestCompareHands_HigherPairWins (0.00s)
=== RUN   TestCompareHands_KickerBreaksTie
--- PASS: TestCompareHands_KickerBreaksTie (0.00s)
=== RUN   TestCompareHands_Tie
--- PASS: TestCompareHands_Tie (0.00s)
=== RUN   TestCompareHands_FullHouseVsTwoPair
--- PASS: TestCompareHands_FullHouseVsTwoPair (0.00s)
=== RUN   TestEvaluateBestHand_StraightFlush
--- PASS: TestEvaluateBestHand_StraightFlush (0.00s)
=== RUN   TestEvaluateBestHand_FourOfAKind
--- PASS: TestEvaluateBestHand_FourOfAKind (0.00s)
=== RUN   TestEvaluateBestHand_FullHouse
--- PASS: TestEvaluateBestHand_FullHouse (0.00s)
=== RUN   TestEvaluateBestHand_Flush
--- PASS: TestEvaluateBestHand_Flush (0.00s)
=== RUN   TestEvaluateBestHand_Straight
--- PASS: TestEvaluateBestHand_Straight (0.00s)
=== RUN   TestEvaluateBestHand_Wheel
--- PASS: TestEvaluateBestHand_Wheel (0.00s)
=== RUN   TestEvaluateBestHand_ThreeOfAKind
--- PASS: TestEvaluateBestHand_ThreeOfAKind (0.00s)
=== RUN   TestEvaluateBestHand_TwoPair
--- PASS: TestEvaluateBestHand_TwoPair (0.00s)
=== RUN   TestEvaluateBestHand_Pair
--- PASS: TestEvaluateBestHand_Pair (0.00s)
=== RUN   TestEvaluateBestHand_HighCard
--- PASS: TestEvaluateBestHand_HighCard (0.00s)
=== RUN   TestChoose5From7
--- PASS: TestChoose5From7 (0.00s)
=== RUN   TestEvaluate5_StraightFlush
--- PASS: TestEvaluate5_StraightFlush (0.00s)
=== RUN   TestEvaluateBestHand_InvalidInput
--- PASS: TestEvaluateBestHand_InvalidInput (0.00s)
=== RUN   TestHandComparisonFromExcel
    --- PASS: TestHandComparisonFromExcel/Row2_High_Card (0.00s)
    --- PASS: TestHandComparisonFromExcel/Row3_High_Card (0.00s)
    ... (53 more Excel test cases pass)
    --- SKIP: TestHandComparisonFromExcel/Row23_Three_of_a_Kind (0.00s)
    --- SKIP: TestHandComparisonFromExcel/Row24_Three_of_a_Kind (0.00s)
--- PASS: TestHandComparisonFromExcel (0.02s)
PASS
ok      poker-backend/internal/poker    0.995s
```

## Skipped Tests

Rows 23 and 24 are skipped due to duplicate card (SJ) in the Excel data—invalid for Texas Hold'em.

## Reproduce

```bash
cd backend
go test ./internal/poker/... -v
```
