package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestConcurrentWrites(t *testing.T) {
	const workers = 5
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			lm, err := NewLockManager("test_lock.txt")
			if err != nil {
				t.Errorf("Worker %d: %v", id, err)
				return
			}
			defer lm.Close()

			if err := lm.AcquireWriteLockBlocking(); err != nil {
				t.Errorf("Worker %d: %v", id, err)
				return
			}

			time.Sleep(100 * time.Millisecond)
			lm.WriteData(fmt.Sprintf("Worker %d", id))
			lm.ReleaseLock()
		}(i)
	}

	wg.Wait()
}
