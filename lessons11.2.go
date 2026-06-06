package main

import (
	"fmt"
	"time"
)

func generateNumbers(ch chan int) {
	for i := 1; i <= 10; i++ {
		ch <- i
	}
	close(ch)
}

func printNumbers(ch chan int) {
	for num := range ch {
		fmt.Println("Получено число:", num)
	}
}

func main() {
	ch := make(chan int)

	go generateNumbers(ch)
	go printNumbers(ch)

	time.Sleep(1 * time.Second)
}
