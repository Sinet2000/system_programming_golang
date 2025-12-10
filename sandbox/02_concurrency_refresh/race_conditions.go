package main

import (
	"log"
	"sync"
	"sync/atomic"
)

func main() {
	times := 0
	for {
		times++
		counter := PackItems(0)
		if counter != 2000 {
			log.Fatalf("it should be 2000 but found %d on execution %d", counter, times)
		}
	}
}

func PackItems(totalItems int32) int32 {
	const workers = 2
	const itemsPerWorker = 1000

	var wg sync.WaitGroup
	itemsPacked := 0

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			// simulate the worker packing items into boxes.
			for j := 0; j < itemsPerWorker; j++ {
				// itemsPacked = totalItems
				// runtime.Gosched() // emulating noise! (idea is to give a hint to the Go scheduler, saying, - 'Hey! Maybe it is a good moent to pause me')
				// itemsPacked++
				// totalItems = itemsPacked // multiple goroutines attemp to modify totalItems concurrently without proper synchronization
				// // a data race occurs, leading to unpredictable and incorrect results

				atomic.AddInt32(&totalItems, int32(itemsPacked)) // to prevent race conditions
				// atomic structures are great when we need to synchronzie a single op, but when we want to synchronize a block of code
				// other tools are a better fit, such as mutexes
			}
		}(i)
	}

	wg.Wait()
	return totalItems
}
