package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

func main() {
	ch := make(chan int)
	wg := &sync.WaitGroup{}
	go func() {
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go Foo(wg, ch)
		}
		wg.Wait()
		close(ch)
	}()
	for {
		v, ok := <-ch
		if !ok {
			return
		}
		fmt.Println("v", v)
	}
}
func Foo(wg *sync.WaitGroup, ch chan int) {
	defer wg.Done()
	ch <- rand.IntN(100)
}
