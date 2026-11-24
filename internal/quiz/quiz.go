// Package quiz holds the correct answers and the global state: the index of the current question.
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

// Check reports whether the answer is correct for the current question and, if so, moves on to the next one.
// hasMore tells whether a question remains afterwards.
func (q *Quiz) Check(answer string) (correct, hasMore bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	correct = q.index < len(q.answers) && normalize(answer) == q.answers[q.index]
	if correct {
		q.index++
	}
	return correct, q.index < len(q.answers)
}

// normalize lowercases the input and strips the whitespace around it.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
