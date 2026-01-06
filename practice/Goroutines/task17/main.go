package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	ParentContext, ParentCancel := context.WithCancel(context.Background())
	MiddleContext, MiddleCancel := context.WithCancel(ParentContext)
	ChildContext, ChildCancel := context.WithCancel(MiddleContext)
	wg := &sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go Foo(ParentContext, wg)
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go Boo(MiddleContext, wg)
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go Zoo(ChildContext, wg)
	}

	time.Sleep(2 * time.Second)
	ChildCancel()
	time.Sleep(2 * time.Second)
	MiddleCancel()
	time.Sleep(2 * time.Second)
	ParentCancel()
	wg.Wait()
	fmt.Println("Done!")

}
func Foo(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("ParentDone")
			return

		case <-time.After(3 * time.Second):
			fmt.Println("ParentDone")
			return
		default:
			fmt.Println("Hello from parent")
			time.Sleep(300 * time.Millisecond)
		}
	}
}
func Boo(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("MiddleDone")
			return

		case <-time.After(3 * time.Second):
			return
		default:
			fmt.Println("Hello from middle	")
			time.Sleep(300 * time.Millisecond)
		}
	}
}
func Zoo(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("ChildtDone")
			return

		case <-time.After(3 * time.Second):
			return
		default:
			fmt.Println("Hello from child")
			time.Sleep(300 * time.Millisecond)
		}
	}
}
