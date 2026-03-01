package main

import "testing"

func TestBestOf7_RoyalFlush(t *testing.T) {
	cards, err := parseCards([]string{"HA", "HK", "HQ", "HJ", "HT", "H9", "H8"})
	if err != nil {
		t.Fatalf("parseCards error: %v", err)
	}
	e, err := bestOf7(cards)
	if err != nil {
		t.Fatalf("bestOf7 error: %v", err)
	}
	if e.Category != "Straight Flush" {
		t.Fatalf("expected Straight Flush, got %s", e.Category)
	}
}

func TestCompareEval_Winner(t *testing.T) {
	// Straight Flush beats Four of a Kind
	sf, _ := parseCards([]string{"HA", "HK", "HQ", "HJ", "HT"})
	fk, _ := parseCards([]string{"CA", "DA", "HA", "SA", "D2"})

	cat1, s1 := eval5(sf)
	cat2, s2 := eval5(fk)

	if compareEval(cat1, s1, cat2, s2) != 1 {
		t.Fatalf("expected straight flush to win")
	}
}