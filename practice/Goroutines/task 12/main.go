package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	wg := sync.WaitGroup{}
	wg.Add(3)
	go Foo(&wg, 1)
	go Foo(&wg, 2)
	go Foo(&wg, 3)
	wg.Wait()
}
func Foo(wg *sync.WaitGroup, n int) {
	defer wg.Done()
	for i := 0; i < 5; i++ {
		fmt.Println("Я горутина", n,
			"делаю вывод на экран", i+1, "раз")
		time.Sleep(1 * time.Second)
	}

}
