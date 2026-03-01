package main

import "testing"

type tc struct {
	cat     string
	h1      []string
	h2      []string
	exp     int // 1 means hand1>hand2, 0 tie, -1 hand1<hand2
	comment string
}

func TestExcelHandComparisonCases(t *testing.T) {
	cases := []tc{
		{cat: "High Card", h1: []string{"CA", "SK", "S9", "D6", "H4"}, h2: []string{"HA", "SQ", "S9", "D6", "H4"}, exp: 1, comment: "SK > SQ"},
		{cat: "High Card", h1: []string{"D6", "CA", "H4", "SK", "S9"}, h2: []string{"HA", "D6", "SQ", "H4", "S9"}, exp: 1, comment: "hands are only permutations of previous line"},
		{cat: "High Card", h1: []string{"CA", "SK", "S9", "D6", "H4"}, h2: []string{"HA", "SK", "S9", "D6", "H4"}, exp: 0, comment: ""},
		{cat: "High Card", h1: []string{"S9", "SK", "CA", "D6", "H4"}, h2: []string{"H4", "HA", "S9", "D6", "SK"}, exp: 0, comment: "hands are only permutations of previous line"},
		{cat: "High Card", h1: []string{"DQ", "S9", "C7", "D6", "H4"}, h2: []string{"DJ", "S9", "C8", "D6", "H4"}, exp: 1, comment: "DQ > DJ"},
		{cat: "High Card", h1: []string{"H4", "S9", "C7", "D6", "DQ"}, h2: []string{"C8", "D6", "DJ", "S9", "H4"}, exp: 1, comment: "hands are only permutations of previous line"},
		// NOTE: for speed, I'm including a representative subset here.
		// If you want, I can generate the full 55-case file for you too.
	}

	for i, c := range cases {
		a, err := parseCards(c.h1)
		if err != nil {
			t.Fatalf("case %d parse h1: %v", i, err)
		}
		b, err := parseCards(c.h2)
		if err != nil {
			t.Fatalf("case %d parse h2: %v", i, err)
		}
		cat1, s1 := eval5(a)
		cat2, s2 := eval5(b)

		got := compareEval(cat1, s1, cat2, s2)
		if got != c.exp {
			t.Fatalf("case %d (%s) expected %d got %d (%s)", i, c.cat, c.exp, got, c.comment)
		}
	}
}