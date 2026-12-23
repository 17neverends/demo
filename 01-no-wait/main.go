package main

import "fmt"

func main() {
	counter := 0
	for range 1000 {
		go func() {
			counter++
		}()
	}
	fmt.Println("Counter:", counter)
}

// go run ./01-no-wait
// go run -race ./01-no-wait
