package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{}
	counter := 0
	n := 1000

	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			counter++
		}()
	}
	wg.Wait()
	fmt.Println("Counter:", counter)
}

// go run ./02-add-done
// go run -race ./02-add-done
