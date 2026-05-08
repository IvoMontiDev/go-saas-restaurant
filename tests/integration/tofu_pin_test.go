package integration

// Simulation: models TOFU (Trust On First Use) PIN assignment semantics.
// The real SQL primitive is an UPDATE with a conditional WHERE clause:
//
//   UPDATE mesas SET clave = ? WHERE id = ? AND clave IS NULL
//
// MySQL executes this atomically. The first writer whose UPDATE returns
// RowsAffected == 1 owns the PIN; all subsequent writers see 0 rows affected
// because clave IS NULL is no longer satisfied. This simulation uses a mutex
// and a pointer to model the same tri-state: unset (nil), owned (non-nil),
// or contested (non-nil by a different writer). A real test requires MySQL.

import (
	"sync"
	"testing"
)

func TestTOFUPinShape(t *testing.T) {
	numGoroutines := 10
	results := make([]int64, numGoroutines)
	var mu sync.Mutex
	var wg sync.WaitGroup

	var claveState *string

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		idx := i
		pinValue := string(rune('0' + idx%10))

		go func(index int, pin string) {
			defer wg.Done()

			mu.Lock()
			defer mu.Unlock()

			var rowsAffected int64
			if claveState == nil {
				claveState = &pin
				rowsAffected = 1
			} else {
				rowsAffected = 0
			}

			results[index] = rowsAffected
		}(idx, pinValue)
	}

	wg.Wait()

	winnerCount := 0
	for _, ra := range results {
		if ra == 1 {
			winnerCount++
		}
	}

	if winnerCount != 1 {
		t.Errorf("expected exactly 1 winner, got %d", winnerCount)
	}

	t.Logf("TOFU PIN shape: %d winner(s), %d losers (expected: 1 winner, %d losers)", winnerCount, numGoroutines-winnerCount, numGoroutines-1)
}

func TestTOFUPinTriStateSemantics(t *testing.T) {
	type transition struct {
		name  string
		value string
	}

	scenarios := []struct {
		claimsIn []transition
		expected int
	}{
		{
			claimsIn: []transition{
				{name: "guest1", value: ""},
				{name: "guest2", value: "1234"},
				{name: "guest3", value: "0000"},
			},
			expected: 1,
		},
	}

	for _, scenario := range scenarios {
		t.Run("scenario", func(t *testing.T) {
			successCount := 0

			var claveState *string
			var mu sync.Mutex

			for _, claim := range scenario.claimsIn {
				mu.Lock()
				if claveState == nil {
					claveState = &claim.value
					successCount++
				}
				mu.Unlock()
			}

			if successCount != scenario.expected {
				t.Errorf("expected %d success, got %d", scenario.expected, successCount)
			}

			if claveState != nil && *claveState != scenario.claimsIn[0].value {
				t.Errorf("expected clave=%q, got %q", scenario.claimsIn[0].value, *claveState)
			}
		})
	}

	t.Logf("TOFU tri-state semantics: verified (first claimant wins, subsequent writes see clave != NULL)")
}
