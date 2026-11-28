package main

import (
	"fmt"
	"sync"
	"time"
)

func sayHello(message string, delay time.Duration, wg *sync.WaitGroup) {
	defer wg.Done() //often use defer here
	time.Sleep(delay)
	fmt.Println("Say Hello", message)
}

func main() {
	/* Things to take note of:
	1. Add wait group outside of the goroutine
	2. Must decrease the counter by calling wg.Done inside the goroutine
	3. Don't forget to call wg.Wait()
	4. Always pass the pointer of the wait group variable instead of a copy
	*/

	var wg sync.WaitGroup
	totalJobs := 5

	for i := 0; i < totalJobs; i++ {
		wg.Add(1) // this should be equal to the number of goroutines
		go sayHello(fmt.Sprintf("Job %d", i), time.Second, &wg)

	}

	wg.Wait()
}
