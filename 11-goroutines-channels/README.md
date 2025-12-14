# Tutorial 11: Goroutines & Channels

## Overview
Goroutines enable lightweight concurrency. Channels allow safe communication between goroutines.

## Goroutines

### Creating Goroutines
```go
func sayHello(name string) {
    fmt.Println("Hello", name)
}

// Run in main thread
sayHello("World")

// Run in separate goroutine
go sayHello("World")

// Main function must wait for goroutines
time.Sleep(1 * time.Second)
```

### Multiple Goroutines
```go
func worker(id int) {
    fmt.Printf("Worker %d started\n", id)
    time.Sleep(1 * time.Second)
    fmt.Printf("Worker %d finished\n", id)
}

func main() {
    for i := 1; i <= 5; i++ {
        go worker(i)
    }
    time.Sleep(2 * time.Second)
}
```

## Channels

### Creating Channels
```go
// Unbuffered channel
ch := make(chan int)

// Buffered channel (capacity 10)
buffered := make(chan int, 10)

// Channel of strings
strCh := make(chan string)

// Receive-only channel
recvCh := make(<-chan int)

// Send-only channel
sendCh := make(chan<- int)
```

### Sending and Receiving
```go
ch := make(chan int)

// Send value
go func() {
    ch <- 42
}()

// Receive value
value := <-ch
fmt.Println(value)  // 42
```

### Closing Channels
```go
ch := make(chan int)

go func() {
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch)  // Signal no more values
}()

// Receive until closed
for value := range ch {
    fmt.Println(value)
}
```

### Checking if Channel is Closed
```go
value, ok := <-ch
if !ok {
    fmt.Println("Channel closed")
}
```

## Select Statement

Handle multiple channels:

```go
func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    
    go func() {
        ch1 <- "hello"
    }()
    
    go func() {
        ch2 <- "world"
    }()
    
    for i := 0; i < 2; i++ {
        select {
        case msg1 := <-ch1:
            fmt.Println("ch1:", msg1)
        case msg2 := <-ch2:
            fmt.Println("ch2:", msg2)
        }
    }
}
```

### Select with Default
```go
select {
case msg := <-ch:
    fmt.Println("Received:", msg)
case <-time.After(1 * time.Second):
    fmt.Println("Timeout")
default:
    fmt.Println("No data available")
}
```

## WaitGroup

Synchronize multiple goroutines:

```go
import "sync"

func main() {
    var wg sync.WaitGroup
    
    wg.Add(3)
    
    go func() {
        fmt.Println("Goroutine 1")
        wg.Done()
    }()
    
    go func() {
        fmt.Println("Goroutine 2")
        wg.Done()
    }()
    
    go func() {
        fmt.Println("Goroutine 3")
        wg.Done()
    }()
    
    wg.Wait()  // Wait for all goroutines to finish
}
```

## Unbuffered vs Buffered Channels

### Unbuffered (Synchronous)
```go
ch := make(chan int)

// Blocks until receiver is ready
ch <- 42

// Blocks until sender sends
value := <-ch
```

### Buffered (Asynchronous)
```go
ch := make(chan int, 2)

ch <- 1  // No block
ch <- 2  // No block
ch <- 3  // Blocks - buffer full

value := <-ch  // Now unblocks
```

## Worker Pool Pattern
```go
func worker(id int, jobs <-chan int, results chan<- int) {
    for job := range jobs {
        results <- job * 2
    }
}

func main() {
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    
    // Start workers
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }
    
    // Send jobs
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Collect results
    for a := 1; a <= 5; a++ {
        <-results
    }
}
```

## Race Condition Prevention

```go
// ❌ Unsafe - race condition
var count int

go func() {
    count++
}()
go func() {
    count++
}()

// ✅ Safe - use channels
ch := make(chan int, 1)
ch <- 0

go func() {
    val := <-ch
    ch <- val + 1
}()

go func() {
    val := <-ch
    ch <- val + 1
}()
```

## Mutex for Shared State
```go
import "sync"

type SafeCounter struct {
    mu sync.Mutex
    v  int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    c.v++
    c.mu.Unlock()
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.v
}
```

## Best Practices

✅ Use channels for communication  
✅ Use mutex for shared state  
✅ Always close channels from sender side  
✅ Range over channels to receive  
✅ Use WaitGroup to synchronize  
✅ Prefer channels over shared memory  
✅ Test with `go test -race`  

## 📝 Exercises

1. Create multiple goroutines that communicate via channel
2. Use WaitGroup to synchronize goroutines
3. Implement worker pool pattern
4. Use select to handle multiple channels
5. Implement timeout with select and time.After

Next: [Backend with Routes](../12-backend-routes/README.md)
