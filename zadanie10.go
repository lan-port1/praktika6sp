package main

import (
    "fmt"
    "sync"
    "time"
)

type Error struct {
    stage string
    value int
    err   string
}

type Pipeline struct {
    errors []Error
    mu     sync.Mutex
}

func (p *Pipeline) addError(stage string, value int, err string) {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    p.errors = append(p.errors, Error{stage, value, err})
}

func (p *Pipeline) reportErrors() {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    fmt.Println("\nОшибки")
    if len(p.errors) == 0 {
        fmt.Println("Ошибок нет")
        return
    }
    
    for _, e := range p.errors {
        fmt.Printf("Стадия %s, значение %d: %s\n", e.stage, e.value, e.err)
    }
}

func stage1(numbers <-chan int, results chan<- int, errors *Pipeline, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for n := range numbers {
        
        if n%10 == 0 { 
            errors.addError("stage1", n, "число делится на 10")
            continue
        }
        
        result := n * 2
        fmt.Printf("Stage1: %d -> %d\n", n, result)
        results <- result
        time.Sleep(100 * time.Millisecond)
    }
}

func stage2(numbers <-chan int, results chan<- int, errors *Pipeline, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for n := range numbers {
        
        if n > 50 { 
            errors.addError("stage2", n, "число больше 50")
            continue
        }
        
        result := n + 5
        fmt.Printf("Stage2: %d -> %d\n", n, result)
        results <- result
        time.Sleep(100 * time.Millisecond)
    }
}

func stage3(numbers <-chan int, results chan<- int, errors *Pipeline, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for n := range numbers {
        
        if n%7 == 0 { 
            errors.addError("stage3", n, "число делится на 7")
            continue
        }
        
        result := n / 2
        fmt.Printf("Stage3: %d -> %d -> Готово!\n", n, result)
        results <- result
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    
    chan1 := make(chan int, 5)
    chan2 := make(chan int, 5)
    chan3 := make(chan int, 5)
    
    errors := &Pipeline{}
    var wg sync.WaitGroup
    
    
    wg.Add(3)
    go stage1(chan1, chan2, errors, &wg)
    go stage2(chan2, chan3, errors, &wg)
    go stage3(chan3, make(chan int), errors, &wg) 
    
    
    for i := 1; i <= 15; i++ {
        chan1 <- i
    }
    close(chan1)
    
    wg.Wait()
    errors.reportErrors()
}
