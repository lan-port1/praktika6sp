package main

import (
    "fmt"
    "sync"
    "time"
)

type Cache struct {
    data map[string]string
    mu   sync.RWMutex 
}

func NewCache() *Cache {
    return &Cache{
        data: make(map[string]string),
    }
}

func (c *Cache) Get(key string) string {
    c.mu.RLock() 
    defer c.mu.RUnlock() 
    
    value, exists := c.data[key]
    if !exists {
        return "не найдено"
    }
    return value
}

func (c *Cache) Set(key string, value string) {
    c.mu.Lock() 
    defer c.mu.Unlock()
    
    
    fmt.Printf("обновление кэша для ключа '%s'...\n", key)
    time.Sleep(100 * time.Millisecond) 
    
    c.data[key] = value
    fmt.Printf("кэш обновлен: %s = %s\n", key, value)
}

func main() {
    
    cache := NewCache()
    
  
    cache.Set("user:1", "Алексей")
    cache.Set("user:2", "Мария")
    
    var wg sync.WaitGroup
    

    fmt.Println(" запускаем читателей ")
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func(readerID int) {
            defer wg.Done()
            
            for j := 0; j < 3; j++ {
                value := cache.Get("user:1")
                fmt.Printf("читатель %d прочитал: user:1 = %s\n", readerID, value)
                time.Sleep(50 * time.Millisecond) 
            }
        }(i)
    }
    
   
    wg.Add(1)
    go func() {
        defer wg.Done()
        time.Sleep(200 * time.Millisecond) 
        fmt.Println("\n начинаем обновление кэша ")
        cache.Set("user:1", "Алексей Шевцов") 
        fmt.Println(" ббновление завершено \n")
    }()
    
  
    wg.Add(1)
    go func() {
        defer wg.Done()
        time.Sleep(300 * time.Millisecond) 
        
        fmt.Println(" новые читатели после обновления")
        for i := 0; i < 3; i++ {
            value := cache.Get("user:1")
            fmt.Printf("новый читатель прочитал: user:1 = %s\n", value)
            time.Sleep(50 * time.Millisecond)
        }
    }()
    
  
    wg.Wait()
    
    
    fmt.Println("\nфинальное состояние кэша")
    fmt.Printf("user:1 = %s\n", cache.Get("user:1"))
    fmt.Printf("user:2 = %s\n", cache.Get("user:2"))
}
