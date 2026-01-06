package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	parentContext, _ := context.WithTimeout(context.Background(), 1*time.Second)
	wg := sync.WaitGroup{}
	wg.Add(1)
	go Work(&wg, parentContext)
	wg.Wait()
}
func Work(wg *sync.WaitGroup, ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Work is canceled")
			wg.Done()
			return
		case <-time.After(2 * time.Second):
			fmt.Println("Work is done")
			wg.Done()
			return

		}
	}
}
