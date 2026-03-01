package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Card struct {
	Rank int  // 2..14 (A=14)
	Suit byte // 'C','D','H','S'
	Raw  string
}

type EvaluateRequest struct {
	// 7 cards: 2 hole + 5 community (order irrelevant)
	Cards []string `json:"cards"`
}

type CompareRequest struct {
	// each is 7 cards
	Player1 []string `json:"player1"`
	Player2 []string `json:"player2"`
}

type ProbabilityRequest struct {
	// Player: exactly 2 hole cards
	Player []string `json:"player"`
	// Community: 0..5 board cards already known
	Community []string `json:"community"`
	Opponents int      `json:"opponents"`
	// recommended: 10_000
	Simulations int `json:"simulations"`
}

type APIResponse struct {
	Result interface{} `json:"result"`
}

type HandEval struct {
	Category string   `json:"category"`
	Best5    []string `json:"best5"`
	Score    []int    `json:"score"` // internal tie-break vector
}

var categoryNames = []string{
	"High Card",
	"One Pair",
	"Two Pair",
	"Three of a Kind",
	"Straight",
	"Flush",
	"Full House",
	"Four of a Kind",
	"Straight Flush",
}

func parseCard(s string) (Card, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ToUpper(s)

	// allow formats like "HA" or "AH"? Your files use "HA" (SuitRank).
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card: %q", s)
	}
	suit := s[0]
	rankChar := s[1]

	if !strings.ContainsRune("CDHS", rune(suit)) {
		return Card{}, fmt.Errorf("invalid suit in card %q", s)
	}

	rank := 0
	switch rankChar {
	case '2', '3', '4', '5', '6', '7', '8', '9':
		rank = int(rankChar - '0')
	case 'T':
		rank = 10
	case 'J':
		rank = 11
	case 'Q':
		rank = 12
	case 'K':
		rank = 13
	case 'A':
		rank = 14
	default:
		return Card{}, fmt.Errorf("invalid rank in card %q", s)
	}

	return Card{Rank: rank, Suit: suit, Raw: s}, nil
}

func parseCards(list []string) ([]Card, error) {
	seen := map[string]bool{}
	out := make([]Card, 0, len(list))
	for _, x := range list {
		c, err := parseCard(x)
		if err != nil {
			return nil, err
		}
		if seen[c.Raw] {
			return nil, fmt.Errorf("duplicate card: %s", c.Raw)
		}
		seen[c.Raw] = true
		out = append(out, c)
	}
	return out, nil
}

func comb5From7(cards []Card) [][]Card {
	// 7 choose 5 = 21
	n := len(cards)
	res := [][]Card{}
	for a := 0; a < n-4; a++ {
		for b := a + 1; b < n-3; b++ {
			for c := b + 1; c < n-2; c++ {
				for d := c + 1; d < n-1; d++ {
					for e := d + 1; e < n; e++ {
						res = append(res, []Card{cards[a], cards[b], cards[c], cards[d], cards[e]})
					}
				}
			}
		}
	}
	return res
}

func ranksDesc(cards []Card) []int {
	r := make([]int, 0, len(cards))
	for _, c := range cards {
		r = append(r, c.Rank)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(r)))
	return r
}

func isFlush(cards []Card) bool {
	s := cards[0].Suit
	for i := 1; i < len(cards); i++ {
		if cards[i].Suit != s {
			return false
		}
	}
	return true
}

func straightHigh(cards []Card) (int, bool) {
	// must be 5 distinct ranks
	set := map[int]bool{}
	ranks := []int{}
	for _, c := range cards {
		if !set[c.Rank] {
			set[c.Rank] = true
			ranks = append(ranks, c.Rank)
		}
	}
	if len(ranks) != 5 {
		return 0, false
	}
	sort.Ints(ranks)

	// wheel A2345
	if ranks[0] == 2 && ranks[1] == 3 && ranks[2] == 4 && ranks[3] == 5 && ranks[4] == 14 {
		return 5, true
	}

	for i := 1; i < 5; i++ {
		if ranks[i] != ranks[i-1]+1 {
			return 0, false
		}
	}
	return ranks[4], true
}

func eval5(cards []Card) (cat int, score []int) {
	flush := isFlush(cards)
	sh, straight := straightHigh(cards)

	counts := map[int]int{}
	for _, c := range cards {
		counts[c.Rank]++
	}

	type rc struct {
		r int
		c int
	}
	pairs := []rc{}
	for r, c := range counts {
		pairs = append(pairs, rc{r: r, c: c})
	}

	// sort by: count desc, rank desc
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].c != pairs[j].c {
			return pairs[i].c > pairs[j].c
		}
		return pairs[i].r > pairs[j].r
	})

	// Straight Flush
	if straight && flush {
		return 8, []int{sh}
	}

	// Four of a kind
	if pairs[0].c == 4 {
		quad := pairs[0].r
		kicker := 0
		for _, p := range pairs[1:] {
			if p.c == 1 {
				kicker = p.r
				break
			}
		}
		return 7, []int{quad, kicker}
	}

	// Full House
	if pairs[0].c == 3 && len(pairs) > 1 && pairs[1].c == 2 {
		return 6, []int{pairs[0].r, pairs[1].r}
	}

	// Flush
	if flush {
		return 5, ranksDesc(cards)
	}

	// Straight
	if straight {
		return 4, []int{sh}
	}

	// Three of a kind
	if pairs[0].c == 3 {
		trip := pairs[0].r
		kickers := []int{}
		for _, p := range pairs[1:] {
			if p.c == 1 {
				kickers = append(kickers, p.r)
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(kickers)))
		return 3, append([]int{trip}, kickers...)
	}

	// Two Pair
	if pairs[0].c == 2 && len(pairs) > 1 && pairs[1].c == 2 {
		highPair := pairs[0].r
		lowPair := pairs[1].r
		kicker := 0
		for _, p := range pairs[2:] {
			if p.c == 1 {
				kicker = p.r
				break
			}
		}
		return 2, []int{highPair, lowPair, kicker}
	}

	// One Pair
	if pairs[0].c == 2 {
		pairRank := pairs[0].r
		kickers := []int{}
		for _, p := range pairs[1:] {
			if p.c == 1 {
				kickers = append(kickers, p.r)
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(kickers)))
		return 1, append([]int{pairRank}, kickers...)
	}

	// High Card
	return 0, ranksDesc(cards)
}

func compareEval(cat1 int, score1 []int, cat2 int, score2 []int) int {
	if cat1 != cat2 {
		if cat1 > cat2 {
			return 1
		}
		return -1
	}
	// lexicographic compare scores
	n := len(score1)
	if len(score2) < n {
		n = len(score2)
	}
	for i := 0; i < n; i++ {
		if score1[i] != score2[i] {
			if score1[i] > score2[i] {
				return 1
			}
			return -1
		}
	}
	if len(score1) == len(score2) {
		return 0
	}
	if len(score1) > len(score2) {
		return 1
	}
	return -1
}

func bestOf7(cards7 []Card) (HandEval, error) {
	if len(cards7) != 7 {
		return HandEval{}, errors.New("need exactly 7 cards for evaluation")
	}
	bestCat := -1
	var bestScore []int
	var best5 []Card

	for _, c5 := range comb5From7(cards7) {
		cat, score := eval5(c5)
		if bestCat == -1 || compareEval(cat, score, bestCat, bestScore) == 1 {
			bestCat = cat
			bestScore = score
			best5 = c5
		}
	}
	out := HandEval{
		Category: categoryNames[bestCat],
		Best5:    []string{best5[0].Raw, best5[1].Raw, best5[2].Raw, best5[3].Raw, best5[4].Raw},
		Score:    append([]int{bestCat}, bestScore...),
	}
	return out, nil
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func evaluateHandler(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": "bad json"}})
		return
	}
	cards, err := parseCards(req.Cards)
	if err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": err.Error()}})
		return
	}
	e, err := bestOf7(cards)
	if err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": err.Error()}})
		return
	}
	writeJSON(w, 200, APIResponse{Result: e})
}

func compareHandler(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": "bad json"}})
		return
	}
	c1, err := parseCards(req.Player1)
	if err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": err.Error()}})
		return
	}
	c2, err := parseCards(req.Player2)
	if err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": err.Error()}})
		return
	}
	if len(c1) != 7 || len(c2) != 7 {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": "player1 and player2 must have 7 cards each"}})
		return
	}

	e1, _ := bestOf7(c1)
	e2, _ := bestOf7(c2)

	// compare using stored score (first int is category)
	cmp := compareEval(e1.Score[0], e1.Score[1:], e2.Score[0], e2.Score[1:])
	winner := "tie"
	if cmp == 1 {
		winner = "player1"
	} else if cmp == -1 {
		winner = "player2"
	}

	writeJSON(w, 200, APIResponse{Result: map[string]interface{}{
		"winner":  winner,
		"hand1":   e1,
		"hand2":   e2,
		"compare": cmp,
	}})
}

func fullDeck() []Card {
	out := make([]Card, 0, 52)
	for _, s := range []byte{'C', 'D', 'H', 'S'} {
		for r := 2; r <= 14; r++ {
			raw := fmt.Sprintf("%c%s", s, rankToChar(r))
			out = append(out, Card{Rank: r, Suit: s, Raw: raw})
		}
	}
	return out
}

func rankToChar(r int) string {
	switch r {
	case 10:
		return "T"
	case 11:
		return "J"
	case 12:
		return "Q"
	case 13:
		return "K"
	case 14:
		return "A"
	default:
		return fmt.Sprintf("%d", r)
	}
}

func removeCards(deck []Card, used []Card) []Card {
	usedSet := map[string]bool{}
	for _, c := range used {
		usedSet[c.Raw] = true
	}
	out := make([]Card, 0, len(deck))
	for _, c := range deck {
		if !usedSet[c.Raw] {
			out = append(out, c)
		}
	}
	return out
}

func probabilityHandler(w http.ResponseWriter, r *http.Request) {
	var req ProbabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": "bad json"}})
		return
	}
	if req.Opponents < 1 {
		req.Opponents = 1
	}
	if req.Simulations <= 0 {
		req.Simulations = 10000
	}

	player, err := parseCards(req.Player)
	if err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": err.Error()}})
		return
	}
	if len(player) != 2 {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": "player must have exactly 2 cards"}})
		return
	}
	community, err := parseCards(req.Community)
	if err != nil {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": err.Error()}})
		return
	}
	if len(community) > 5 {
		writeJSON(w, 400, APIResponse{Result: map[string]string{"error": "community must be 0..5 cards"}})
		return
	}

	rand.Seed(time.Now().UnixNano())

	wins := 0
	ties := 0
	losses := 0

	baseUsed := append([]Card{}, player...)
	baseUsed = append(baseUsed, community...)

	deck := removeCards(fullDeck(), baseUsed)

	for i := 0; i < req.Simulations; i++ {
		// shuffle deck copy
		d := append([]Card{}, deck...)
		rand.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })

		// complete community to 5
		board := append([]Card{}, community...)
		needBoard := 5 - len(board)
		board = append(board, d[:needBoard]...)
		pos := needBoard

		// build player7
		p7 := []Card{player[0], player[1], board[0], board[1], board[2], board[3], board[4]}
		pEval, _ := bestOf7(p7)

		// deal opponents and compare best hand
		bestOppCmp := -1 // -1 means player better than all so far
		oppTieAll := true

		for o := 0; o < req.Opponents; o++ {
			oh1 := d[pos]
			oh2 := d[pos+1]
			pos += 2
			o7 := []Card{oh1, oh2, board[0], board[1], board[2], board[3], board[4]}
			oEval, _ := bestOf7(o7)

			cmp := compareEval(pEval.Score[0], pEval.Score[1:], oEval.Score[0], oEval.Score[1:])
			if cmp == -1 {
				bestOppCmp = -2 // player loses to someone
				oppTieAll = false
				break
			}
			if cmp != 0 {
				oppTieAll = false
			}
		}

		if bestOppCmp == -2 {
			losses++
		} else if oppTieAll {
			ties++
		} else {
			wins++
		}
	}

	writeJSON(w, 200, APIResponse{Result: map[string]interface{}{
		"wins":         wins,
		"ties":         ties,
		"losses":       losses,
		"simulations":  req.Simulations,
		"winProb":      float64(wins) / float64(req.Simulations),
		"tieProb":      float64(ties) / float64(req.Simulations),
		"loseProb":     float64(losses) / float64(req.Simulations),
		"opponents":    req.Opponents,
		"communityLen": len(community),
	}})
}

func main() {
	// nice homepage so browser doesn't show 404
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("Poker API is running. Use POST /evaluate, /compare, /probability"))
	})

	http.HandleFunc("/evaluate", evaluateHandler)
	http.HandleFunc("/compare", compareHandler)
	http.HandleFunc("/probability", probabilityHandler)

	fmt.Println("Poker API running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}