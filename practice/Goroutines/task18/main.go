package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	n := rand.Intn(10000)
	wg := &sync.WaitGroup{}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go Gardener(wg)
	}
	wg.Wait()
	fmt.Println("done")
}
func Gardener(wg *sync.WaitGroup) {
	defer wg.Done()
	n := rand.Intn(5) + 5
	n *= 1000
	fmt.Println("Я огородник, я начал поливать область!")
	time.Sleep(time.Duration(n) * time.Millisecond)
	fmt.Println("Я огородник, я закончил полив!")
}
