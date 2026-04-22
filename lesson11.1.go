package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)

		go func(id int) {

			defer wg.Done()

			fmt.Printf("Горутина %d начала работу\n", id)
			fmt.Printf("Горутина %d завершила работу\n", id)

		}(i)
	}
	wg.Wait()
	fmt.Println("Все задачи выполнены. Программа завершается.")
}
