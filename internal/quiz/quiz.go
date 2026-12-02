// Package quiz holds the correct answers and the global state: the current question and the answers guessed so far.
package quiz

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

type answer struct {
	Value string `json:"value"`
	Code  int    `json:"code"`
}

type Quiz struct {
	mu       sync.Mutex
	warmup   string
	warmedUp bool
	answers  []answer

	// index is the current question, the one the player is expected to answer now.
	index int

	// solved holds the codes of the answers guessed correctly so far, in order.
	solved []int
}

// State is the part of the quiz shown to the player.
type State struct {
	HasMore   bool  `json:"hasMore"`
	SlotCount int   `json:"slotCount"`
	Solved    []int `json:"solved"`
}

// Load reads the warmup and quiz answers from a JSON file.
func Load(path string) (*Quiz, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config struct {
		Warmup string   `json:"warmup"`
		Quiz   []answer `json:"quiz"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if strings.TrimSpace(config.Warmup) == "" {
		return nil, fmt.Errorf("%s: warmup answer is empty", path)
	}
	return &Quiz{warmup: config.Warmup, answers: config.Quiz}, nil
}

// State returns the current state.
func (q *Quiz) State() State {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.snapshot()
}

// Check reports whether the answer is correct for the current question. A correct answer is
// recorded and moves the quiz on to the next question. It returns the state after that.
func (q *Quiz) Check(guess string) (state State, correct bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	guess = normalize(guess)
	if !q.warmedUp {
		q.warmedUp = guess == q.warmup
		return q.snapshot(), q.warmedUp
	}

	correct = q.index < len(q.answers) && guess == q.answers[q.index].Value
	if correct {
		q.solved = append(q.solved, q.answers[q.index].Code)
		q.index++
	}
	return q.snapshot(), correct
}

// snapshot copies the state so the caller does not share memory with the quiz; q.mu must be held.
func (q *Quiz) snapshot() State {
	solved := make([]int, len(q.solved))
	copy(solved, q.solved)
	slotCount := 0
	if q.warmedUp {
		slotCount = len(q.answers)
	}
	return State{HasMore: !q.warmedUp || q.index < len(q.answers), SlotCount: slotCount, Solved: solved}
}

// normalize lowercases the input and strips the whitespace around it.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
