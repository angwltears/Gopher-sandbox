package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	go func() {
		i := rand.IntN(9) + 1
		i *= 100
		time.Sleep(time.Duration(i) * time.Millisecond)
		fmt.Println(i)
		ch1 <- rand.IntN(1000)

	}()
	go func() {
		i := rand.IntN(10) + 1
		i *= 100
		time.Sleep(time.Duration(i) * time.Millisecond)
		fmt.Println(i)
		ch2 <- rand.IntN(1000)

	}()
	time.Sleep(500 * time.Millisecond)
	select {
	case msg := <-ch1:
		fmt.Println("Отработала первая секция")
		fmt.Println("Значение: ", msg)
	case msg := <-ch2:
		fmt.Println("Отработала первая секция")
		fmt.Println("Значение: ", msg)
	default:
		fmt.Println("Отработала секция 3")
	}

}
