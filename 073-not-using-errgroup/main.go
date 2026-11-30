// Mistake #73: Not using errgroup
//
// A WaitGroup waits for goroutines but has no place for their errors and no way
// to stop the others when one fails. errgroup.WithContext returns the first
// error and cancels the context shared by the rest.
package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	mistake()
	fix()
}

// fetch simulates a call that takes 100ms and returns id*10. The call with
// id 2 fails right away. It gives up early if ctx is canceled.
func fetch(ctx context.Context, id int) (int, error) {
	if id == 2 {
		return 0, fmt.Errorf("fetch %d: failed", id)
	}

	select {
	case <-time.After(100 * time.Millisecond):
		return id * 10, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func fetchAllMistake(ctx context.Context, ids []int) ([]int, error) {
	results := make([]int, len(ids))
	var wg sync.WaitGroup

	for i, id := range ids {
		wg.Add(1)

		go func() {
			defer wg.Done()
			v, err := fetch(ctx, id)
			if err != nil {
				return
			}

			results[i] = v
		}()
	}

	wg.Wait()

	return results, nil
}

func mistake() {
	start := time.Now()
	results, err := fetchAllMistake(context.Background(), []int{1, 2, 3})

	fmt.Printf("mistake: results %v, err %v, took %v\n", results, err, time.Since(start))
}

func fetchAllFix(ctx context.Context, ids []int) ([]int, error) {
	results := make([]int, len(ids))
	g, ctx := errgroup.WithContext(ctx)

	for i, id := range ids {
		g.Go(func() error {
			v, err := fetch(ctx, id)
			if err != nil {
				return err
			}

			results[i] = v
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return results, nil
}

func fix() {
	start := time.Now()
	results, err := fetchAllFix(context.Background(), []int{1, 2, 3})

	fmt.Printf("fix: results %v, err %v, took %v\n", results, err, time.Since(start))
}
