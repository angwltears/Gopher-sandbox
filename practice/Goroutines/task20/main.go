package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"sync"
)

func main() {
	slc := make([]string, 0)
	wg := &sync.WaitGroup{}
	mtx := &sync.Mutex{}
	n := rand.Intn(10000)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mtx.Lock()
			slc = append(slc, strconv.Itoa(i))
			mtx.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(slc)
}
