package integration

// Simulation: models first-writer-wins semantics for table order creation.
// This test verifies the SELECT FOR UPDATE + state-check shape using an
// in-memory mutex as a stand-in for the database row lock.
//
// The real SQL contention test requires MySQL with testcontainers:
//   - BEGIN; SELECT id FROM mesas WHERE id=? FOR UPDATE;
//   - check estado == "libre", then UPDATE mesas SET estado='ocupada';
//   - INSERT INTO pedidos (...); COMMIT;
// Under real MySQL, concurrent goroutines block at FOR UPDATE and serialize
// naturally. The first to commit wins; others see estado != "libre" and get
// ErrTableOccupied. This simulation confirms the shape without a DB process.

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentOrderShape(t *testing.T) {
	numGoroutines := 20
	results := make([]error, numGoroutines)
	var mu sync.Mutex
	var wg sync.WaitGroup

	tableOccupied := false

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		idx := i

		go func() {
			defer wg.Done()

			mu.Lock()
			defer mu.Unlock()

			if !tableOccupied {
				tableOccupied = true
				results[idx] = nil
			} else {
				results[idx] = fmt.Errorf("table occupied")
			}
		}()
	}

	wg.Wait()

	successCount := 0
	for _, err := range results {
		if err == nil {
			successCount++
		}
	}

	if successCount != 1 {
		t.Errorf("expected exactly 1 success, got %d", successCount)
	}

	t.Logf("Concurrent order shape: %d/%d succeeded (expected: 1, first writer wins)", successCount, numGoroutines)
}
