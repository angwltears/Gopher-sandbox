package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	ch := make(chan string)
	wg := &sync.WaitGroup{}
	go func() {
		defer close(ch)
		n := rand.Intn(100)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go Foo(wg, ch)
		}
		wg.Wait()
	}()
	for v := range ch {
		fmt.Println(v)
	}
}
func Foo(wg *sync.WaitGroup, ch chan<- string) {
	defer wg.Done()
	i := rand.Intn(8) + 3
	i *= 100
	time.Sleep(time.Duration(i) * time.Millisecond)
	length := 5
	ran_str := make([]byte, length)
	for i := 0; i < length; i++ {
		ran_str[i] = byte(65 + rand.Intn(26))
	}
	str := string(ran_str)
	ch <- str

}
