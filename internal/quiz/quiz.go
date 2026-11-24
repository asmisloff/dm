// Package quiz holds the correct answers and the global state: the current question and the answers guessed so far.
package quiz

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

type Quiz struct {
	mu      sync.Mutex
	answers []string

	// index is the current question, the one the player is expected to answer now.
	index int

	// solved holds the answers guessed correctly so far, in order.
	solved []string
}

// State is the part of the quiz shown to the player.
type State struct {
	HasMore bool     `json:"hasMore"`
	Solved  []string `json:"solved"`
}

// Load reads the correct answers from a JSON file containing an array of strings.
func Load(path string) (*Quiz, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var answers []string
	if err := json.Unmarshal(data, &answers); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &Quiz{answers: answers}, nil
}

// State returns the current state.
func (q *Quiz) State() State {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.snapshot()
}

// Check reports whether the answer is correct for the current question. A correct answer is
// recorded and moves the quiz on to the next question. It returns the state after that.
func (q *Quiz) Check(answer string) (state State, correct bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	correct = q.index < len(q.answers) && normalize(answer) == q.answers[q.index]
	if correct {
		q.solved = append(q.solved, q.answers[q.index])
		q.index++
	}
	return q.snapshot(), correct
}

// snapshot copies the state so the caller does not share memory with the quiz; q.mu must be held.
func (q *Quiz) snapshot() State {
	solved := make([]string, len(q.solved))
	copy(solved, q.solved)
	return State{HasMore: q.index < len(q.answers), Solved: solved}
}

// normalize lowercases the input and strips the whitespace around it.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
