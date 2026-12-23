package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{}
	counter := 0
	for range 1000 {
		wg.Go(func() {
			counter++
		})
	}
	wg.Wait()
	fmt.Println("Counter:", counter)
}

// go run ./03-wg-go
// go run -race ./03-wg-go
