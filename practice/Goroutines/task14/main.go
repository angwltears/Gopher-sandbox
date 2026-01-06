package main

import (
	"fmt"
	"time"
)

func main() {
	chint := make(chan int)
	chstring := make(chan string)
	chfloat64 := make(chan float64)

	go func() {
		i := 0
		for {

			time.Sleep(300 * time.Millisecond)
			chint <- i
			i++
		}
	}()
	go func() {
		for {
			time.Sleep(1000 * time.Millisecond)
			chstring <- "Hello World"
		}
	}()
	go func() {
		i := 0.0
		for {
			chfloat64 <- i
			i += 1.5
			time.Sleep(5 * time.Second)
		}
	}()
	for {
		select {
		case i := <-chint:
			fmt.Println(i)
		case i := <-chstring:
			fmt.Println(i)
		case i := <-chfloat64:
			fmt.Println(i)
		}
	}
}
