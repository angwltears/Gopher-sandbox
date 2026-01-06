package main

import (
	"fmt"
	"sync"
)

func main() {
	n := 10
	mtx := sync.Mutex{}
	wg := &sync.WaitGroup{}
	for i := 0; i < 500; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mtx.Lock()
			n++
			mtx.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(n)

}
