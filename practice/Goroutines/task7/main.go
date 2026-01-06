package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ParentContext, CloseParent := context.WithCancel(context.Background())
	ChildContext, CloseChild := context.WithCancel(ParentContext)
	go foo(ParentContext)
	go boo(ChildContext)

	time.Sleep(2 * time.Second)
	CloseParent()
	CloseChild()
	fmt.Println("Child closed")
	time.Sleep(2 * time.Second)
	CloseParent()
	time.Sleep(2 * time.Second)
	fmt.Println("Main closed")

}
func foo(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("done")
			return
		default:
			time.Sleep(200 * time.Millisecond)
			fmt.Println("hello from foo")
		}
	}
}
func boo(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("done")
			return
		default:
			time.Sleep(200 * time.Millisecond)
			fmt.Println("hello from foo")
		}
	}
}
