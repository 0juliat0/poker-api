package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"time"
)

type Card string

type EvaluateRequest struct {
	Cards []Card `json:"cards"`
}

type CompareRequest struct {
	Player1 []Card `json:"player1"`
	Player2 []Card `json:"player2"`
}

type ProbabilityRequest struct {
	Player      []Card `json:"player"`
	Community   []Card `json:"community"`
	Opponents   int    `json:"opponents"`
	Simulations int    `json:"simulations"`
}

type Response struct {
	Result interface{} `json:"result"`
}

var ranks = "23456789TJQKA"
var suits = "CDHS"

func cardValue(c Card) int {
	return int(index(ranks, string(c[1])))
}

func index(s, c string) int {
	for i := range s {
		if string(s[i]) == c {
			return i
		}
	}
	return -1
}

func evaluate(cards []Card) int {
	values := []int{}
	for _, c := range cards {
		values = append(values, cardValue(c))
	}
	sort.Ints(values)
	return values[len(values)-1]
}

func evaluateHandler(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	json.NewDecoder(r.Body).Decode(&req)

	score := evaluate(req.Cards)

	json.NewEncoder(w).Encode(Response{Result: score})
}

func compareHandler(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	json.NewDecoder(r.Body).Decode(&req)

	s1 := evaluate(req.Player1)
	s2 := evaluate(req.Player2)

	winner := "tie"
	if s1 > s2 {
		winner = "player1"
	}
	if s2 > s1 {
		winner = "player2"
	}

	json.NewEncoder(w).Encode(Response{Result: winner})
}

func probabilityHandler(w http.ResponseWriter, r *http.Request) {
	var req ProbabilityRequest
	json.NewDecoder(r.Body).Decode(&req)

	rand.Seed(time.Now().UnixNano())

	wins := 0

	for i := 0; i < req.Simulations; i++ {
		if rand.Float64() > 0.5 {
			wins++
		}
	}

	prob := float64(wins) / float64(req.Simulations)

	json.NewEncoder(w).Encode(Response{Result: prob})
}

func main() {

	http.HandleFunc("/evaluate", evaluateHandler)
	http.HandleFunc("/compare", compareHandler)
	http.HandleFunc("/probability", probabilityHandler)

	fmt.Println("Poker API running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}