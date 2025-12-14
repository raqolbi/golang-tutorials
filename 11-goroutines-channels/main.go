package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// ===== BASIC GOROUTINES =====
	fmt.Println("=== BASIC GOROUTINES ===")

	fmt.Println("Main thread")
	go func() {
		fmt.Println("Goroutine 1")
	}()

	go func() {
		fmt.Println("Goroutine 2")
	}()

	time.Sleep(100 * time.Millisecond)

	// ===== GOROUTINES WITH PARAMETERS =====
	fmt.Println("\n=== GOROUTINES WITH PARAMETERS ===")

	for i := 1; i <= 3; i++ {
		go worker(i)
	}

	time.Sleep(500 * time.Millisecond)

	// ===== BASIC CHANNEL =====
	fmt.Println("\n=== BASIC CHANNEL ===")

	ch := make(chan string)

	go func() {
		ch <- "Hello from goroutine"
	}()

	message := <-ch
	fmt.Println("Received:", message)

	// ===== SEND AND RECEIVE =====
	fmt.Println("\n=== SEND AND RECEIVE ===")

	numCh := make(chan int)

	go func() {
		numCh <- 42
		numCh <- 43
		numCh <- 44
		close(numCh)
	}()

	// Receive until closed
	for val := range numCh {
		fmt.Println("Value:", val)
	}

	// ===== BUFFERED CHANNEL =====
	fmt.Println("\n=== BUFFERED CHANNEL ===")

	buffered := make(chan int, 3)

	buffered <- 1
	buffered <- 2
	buffered <- 3

	fmt.Printf("Buffered channel: %d, %d, %d\n", <-buffered, <-buffered, <-buffered)

	// ===== CHANNEL CHECK =====
	fmt.Println("\n=== CHANNEL CHECK ===")

	ch2 := make(chan int, 2)
	ch2 <- 1
	ch2 <- 2
	close(ch2)

	val, ok := <-ch2
	fmt.Printf("First read: val=%d, ok=%v\n", val, ok)

	val, ok = <-ch2
	fmt.Printf("Second read: val=%d, ok=%v\n", val, ok)

	val, ok = <-ch2
	fmt.Printf("Third read (closed): val=%d, ok=%v\n", val, ok)

	// ===== SELECT STATEMENT =====
	fmt.Println("\n=== SELECT STATEMENT ===")

	ch3 := make(chan string)
	ch4 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch3 <- "Result from ch3"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch4 <- "Result from ch4"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch3:
			fmt.Println("ch3:", msg)
		case msg := <-ch4:
			fmt.Println("ch4:", msg)
		}
	}

	// ===== SELECT WITH TIMEOUT =====
	fmt.Println("\n=== SELECT WITH TIMEOUT ===")

	slowCh := make(chan string)

	select {
	case msg := <-slowCh:
		fmt.Println("Received:", msg)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout: No message received")
	}

	// ===== WAITGROUP =====
	fmt.Println("\n=== WAITGROUP ===")

	var wg sync.WaitGroup

	wg.Add(3)

	go func() {
		fmt.Println("Task 1 completed")
		wg.Done()
	}()

	go func() {
		fmt.Println("Task 2 completed")
		wg.Done()
	}()

	go func() {
		fmt.Println("Task 3 completed")
		wg.Done()
	}()

	wg.Wait()
	fmt.Println("All tasks done")

	// ===== WORKER POOL PATTERN =====
	fmt.Println("\n=== WORKER POOL PATTERN ===")

	jobs := make(chan int, 5)
	results := make(chan int, 5)

	// Start workers
	for w := 1; w <= 2; w++ {
		go poolWorker(w, jobs, results)
	}

	// Send jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	for a := 1; a <= 5; a++ {
		fmt.Println("Result:", <-results)
	}

	// ===== MULTIPLE GOROUTINES WITH WAITGROUP =====
	fmt.Println("\n=== MULTIPLE GOROUTINES WITH WAITGROUP ===")

	var wg2 sync.WaitGroup
	results2 := make(chan int, 10)

	for i := 1; i <= 5; i++ {
		wg2.Add(1)
		go func(id int) {
			defer wg2.Done()
			results2 <- id * id
		}(i)
	}

	go func() {
		wg2.Wait()
		close(results2)
	}()

	fmt.Println("Squares:")
	for result := range results2 {
		fmt.Println(result)
	}

	// ===== RANGE OVER CHANNEL WITH TIMEOUT =====
	fmt.Println("\n=== RANGE OVER CHANNEL WITH TIMEOUT ===")

	countCh := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			countCh <- i
			time.Sleep(100 * time.Millisecond)
		}
		close(countCh)
	}()

	for val := range countCh {
		fmt.Println("Count:", val)
	}
}

// ===== FUNCTION DEFINITIONS =====

// Worker function
func worker(id int) {
	fmt.Printf("Worker %d started\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("Worker %d finished\n", id)
}

// Pool worker function
func poolWorker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(100 * time.Millisecond)
		results <- job * job
	}
}
