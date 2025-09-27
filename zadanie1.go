package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
 
    var count int
    var mu sync.Mutex
    
   
    var wg sync.WaitGroup

    numGoroutines := 100
 
    for i := 0; i < numGoroutines; i++ {
        wg.Add(1) 
        
        go func(id int) {
            defer wg.Done() 
      
            time.Sleep(time.Millisecond * 10)
              
            mu.Lock()
            count++
            fmt.Printf("горутина %d увеличила счетчик, теперь: %d\n", id, count)
            mu.Unlock()
        }(i)
    }
    
    wg.Wait()

    fmt.Printf("\nитоговое количество просмотров: %d\n", count)

}
