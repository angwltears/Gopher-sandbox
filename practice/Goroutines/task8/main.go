package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	parentContext, parentCancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go Work(wg, parentContext, 1)
	wg.Add(1)
	go Work(wg, parentContext, 2)
	wg.Add(1)
	go Work(wg, parentContext, 3)
	time.Sleep(2 * time.Second)
	parentCancel()
	wg.Wait()
	fmt.Println("All goroutines done")
}
func Work(wg *sync.WaitGroup, ctx context.Context, n int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker: ", n, "Get done message, Work is over")
			return
		default:
			fmt.Println("Worker:", n, "Working...")
			time.Sleep(500 * time.Microsecond)
		}
	}
}
