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
	go WorkerA(parentContext, parentCancel, wg)
	wg.Add(1)
	go WorkerB(parentContext, wg)
	wg.Wait()
	fmt.Println("Done Main")

}
func WorkerA(ctx context.Context, cancelctx context.CancelFunc, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Done A")
			return
		case <-time.After(3 * time.Second):
			fmt.Println("Error(WorkerA")
			cancelctx()
		}
	}
}
func WorkerB(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		time.Sleep(500 * time.Millisecond)
		select {
		case <-ctx.Done():
			fmt.Println("Done B")
			return
		default:
			fmt.Println("WorkerB")
		}
	}
}
