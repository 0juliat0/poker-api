package main

import "testing"

func TestEvaluate_ReturnsScore(t *testing.T) {
	score := evaluate([]Card{"HA", "HK", "HQ", "HJ", "HT", "H9", "H8"})
	if score < 0 {
		t.Fatalf("expected score >= 0, got %d", score)
	}
}

func TestCompare_Tie(t *testing.T) {
	s1 := evaluate([]Card{"HA", "HK", "HQ", "HJ", "HT", "H9", "H8"})
	s2 := evaluate([]Card{"HA", "HK", "HQ", "HJ", "HT", "H9", "H8"})
	if s1 != s2 {
		t.Fatalf("expected tie, got %d vs %d", s1, s2)
	}
}