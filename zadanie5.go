package main

import (
    "fmt"
    "sync"
    "time"
)

type Cache struct {
    items map[string]struct {
        value string
        time  time.Time
    }
    mu  sync.RWMutex
    ttl time.Duration
}

func NewCacheV1(ttl time.Duration) *Cache {
    c := &Cache{items: make(map[string]struct {
        value string
        time  time.Time
    }), ttl: ttl}
    go c.cleanV1()
    return c
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items[key] = struct {
        value string
        time  time.Time
    }{value, time.Now()}
}

func (c *Cache) GetV1(key string) string {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    if item, ok := c.items[key]; ok {
        return item.value
    }
    return ""
}

func (c *Cache) cleanV1() {
    for {
        time.Sleep(time.Second)
        c.mu.Lock()
        for k, item := range c.items {
            if time.Since(item.time) > c.ttl {
                delete(c.items, k)
                fmt.Printf("V1 Удален: %s\n", k)
            }
        }
        c.mu.Unlock()
    }
}

func NewCacheV2(ttl time.Duration) *Cache {
    c := &Cache{items: make(map[string]struct {
        value string
        time  time.Time
    }), ttl: ttl}
    go c.cleanV2()
    return c
}

func (c *Cache) GetV2(key string) string {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    if item, ok := c.items[key]; ok {
        item.time = time.Now() 
        c.items[key] = item
        return item.value
    }
    return ""
}

func (c *Cache) cleanV2() {
    for {
        time.Sleep(time.Second)
        c.mu.Lock()
        for k, item := range c.items {
            if time.Since(item.time) > c.ttl {
                delete(c.items, k)
                fmt.Printf("V2 Удален: %s\n", k)
            }
        }
        c.mu.Unlock()
    }
}

func main() {
    fmt.Println(" V1: удаление через 3 сек после создания ")
    c1 := NewCacheV1(3 * time.Second)
    c1.Set("test", "value")
    
    for i := 1; i <= 5; i++ {
        fmt.Printf("чтение %d: %s\n", i, c1.GetV1("test"))
        time.Sleep(time.Second)
    }
    
    fmt.Println("\n V2: удаление через 3 сек после последнего чтения ")
    c2 := NewCacheV2(3 * time.Second)
    c2.Set("test", "value")
    
    for i := 1; i <= 5; i++ {
        fmt.Printf("Чтение %d: %s\n", i, c2.GetV2("test"))
        time.Sleep(2 * time.Second)
    }
}
