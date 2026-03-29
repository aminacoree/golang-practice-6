package main

import (
	"fmt"
	"sync"
)

func main() {
	unsafeMap := make(map[string]int)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(key int) {
			defer wg.Done()
			unsafeMap["key"] = key
		}(i)
	}

	wg.Wait()

	value := unsafeMap["key"]
	fmt.Printf("unsafe value: %d\n", value)
}
