//go:build dev

package seed_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"roomies/internal/seed"
	"roomies/internal/tasks"
	"roomies/internal/testdb"
)

func TestRun(t *testing.T) {
	ctx := context.Background()
	st := testdb.New(t)
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	if err := seed.Run(ctx, st, now); err != nil {
		t.Fatal(err)
	}
	if err := seed.Run(ctx, st, now); !errors.Is(err, seed.ErrExists) {
		t.Errorf("second run = %v", err)
	}
	households, err := st.ListHouseholds(ctx)
	if err != nil || len(households) != 1 {
		t.Fatalf("households = %v, %v", households, err)
	}
	snap, err := tasks.Load(ctx, st.Queries, households[0], now)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range snap.Tasks {
		if !task.Recurring() {
			continue
		}
		sum := 0.0
		for _, b := range task.Balances {
			sum += b
		}
		if len(task.Completions) < 3 || task.Next == nil || math.Abs(sum) > 1e-9 {
			t.Errorf("%s: %d completions, next %v, balance sum %g", task.Title, len(task.Completions), task.Next, sum)
		}
	}
}
