package main

import (
    "fmt"
    "sync"
    "time"
)

type Metrics struct {
    mu             sync.RWMutex
    successCount   int
    errorCount     int
    totalTime      time.Duration
    requestCount   int
}

func (m *Metrics) AddSuccess(duration time.Duration) {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    m.successCount++
    m.requestCount++
    m.totalTime += duration
}

func (m *Metrics) AddError() {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    m.errorCount++
    m.requestCount++
}

func (m *Metrics) Report() {
    m.mu.RLock()
    defer m.mu.RUnlock()
    
    avgTime := time.Duration(0)
    if m.requestCount > 0 {
        avgTime = m.totalTime / time.Duration(m.requestCount)
    }
    
    fmt.Println("\nМетрики")
    fmt.Printf("успешные запросы: %d\n", m.successCount)
    fmt.Printf("ошибки: %d\n", m.errorCount)
    fmt.Printf("всего запросов: %d\n", m.requestCount)
    fmt.Printf("среднее время: %v\n", avgTime)
    
    successRate := 0.0
    if m.requestCount > 0 {
        successRate = float64(m.successCount) / float64(m.requestCount) * 100
    }
    fmt.Printf("успешность: %.1f%%\n", successRate)
}

func makeRequest(workerID int, metrics *Metrics, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 1; i <= 5; i++ {
        start := time.Now()
        
        
        time.Sleep(time.Duration(100+workerID*10) * time.Millisecond)
        
        
        if i%3 != 0 { 
            metrics.AddSuccess(time.Since(start))
            fmt.Printf("Worker %d: запрос %d УСПЕХ\n", workerID, i)
        } else {
            metrics.AddError()
            fmt.Printf("Worker %d: запрос %d ОШИБКА\n", workerID, i)
        }
    }
}

func main() {
    metrics := &Metrics{}
    var wg sync.WaitGroup
    
    
    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go makeRequest(i, metrics, &wg)
    }
    
    wg.Wait()
    metrics.Report()
}
