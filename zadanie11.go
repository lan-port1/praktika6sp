package main

import (
    "fmt"
    "sync"
    "time"
)

type Cinema struct {
    seats [38]bool 
    mu    sync.Mutex
}

func (c *Cinema) BookSeat(seatNumber int, user string) bool {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    if seatNumber < 1 || seatNumber > 38 {
        fmt.Printf("%s: место %d не существует\n", user, seatNumber)
        return false
    }
    
    if c.seats[seatNumber-1] {
        fmt.Printf("%s: место %d уже занято\n", user, seatNumber)
        return false
    }
    
    c.seats[seatNumber-1] = true
    fmt.Printf("%s: забронировал место %d\n", user, seatNumber)
    return true
}

func (c *Cinema) ShowSeats() {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    fmt.Println("\n=== Состояние мест ===")
    for i, booked := range c.seats {
        status := "свободно"
        if booked {
            status = "занято"
        }
        fmt.Printf("Место %d: %s\n", i+1, status)
    }
}

func userBooking(user string, cinema *Cinema, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 5; i++ {
        seat := (len(user)*10 + i) % 38 
        if seat == 0 {
            seat = 1
        }
        
        cinema.BookSeat(seat, user)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    cinema := &Cinema{}
    var wg sync.WaitGroup
    
    
    cinema.ShowSeats()
    
    
    users := []string{"Анна", "Борис", "Виктор", "Дарья"}
    for _, user := range users {
        wg.Add(1)
        go userBooking(user, cinema, &wg)
    }
    
    wg.Wait()
    
    
    cinema.ShowSeats()
}
