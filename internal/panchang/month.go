package panchang

import (
	"fmt"
	"sync"
	"time"
)

// DateError says which date of a month failed.
type DateError struct {
	Date string
	Err  error
}

func (e *DateError) Error() string { return fmt.Sprintf("%s: %v", e.Date, e.Err) }
func (e *DateError) Unwrap() error { return e.Err }

// ComputeMonth works out every day of a month, each exactly as Compute gives it, on up
// to workers goroutines. Each takes a run of consecutive days, which share the new moons
// and the sun's entry into a sign.
func ComputeMonth(year int, month time.Month, place Place, workers int) ([]Day, error) {
	if place.Zone == nil {
		place.Zone = time.UTC
	}
	count := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	workers = min(max(workers, 1), count)
	days, errs := make([]Day, count), make([]error, count)
	var wait sync.WaitGroup
	for n := range workers {
		from, until := n*count/workers, (n+1)*count/workers
		wait.Go(func() {
			run := almanac{place: place}
			for i := from; i < until; i++ {
				if days[i], errs[i] = run.day(time.Date(year, month, i+1, 12, 0, 0, 0, place.Zone)); errs[i] != nil {
					return
				}
			}
		})
	}
	wait.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, &DateError{Date: time.Date(year, month, i+1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), Err: err}
		}
	}
	return days, nil
}
