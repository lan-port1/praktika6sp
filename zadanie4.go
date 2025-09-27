package main

import (
    "fmt"
    "sync"
    "time"
)

type VoteCounter struct {
    votes map[string]int
    mu    sync.Mutex
}

func (vc *VoteCounter) AddVote(candidate string) {
    vc.mu.Lock()
    defer vc.mu.Unlock()
    
    vc.votes[candidate]++
    fmt.Printf("голос за %s. всего: %d\n", candidate, vc.votes[candidate])
}

func (vc *VoteCounter) GetResults() {
    vc.mu.Lock()
    defer vc.mu.Unlock()
    
    fmt.Println("\nрезультаты голосования ")
    for candidate, votes := range vc.votes {
        fmt.Printf("%s: %d голосов\n", candidate, votes)
    }
}

func voter(id int, candidates []string, vc *VoteCounter, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 3; i++ {
        candidate := candidates[(id+i)%len(candidates)]
        vc.AddVote(candidate)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    vc := &VoteCounter{votes: make(map[string]int)}
    candidates := []string{"Андрей", "Не Андрей", "Сухарики"}
    var wg sync.WaitGroup
    
    for i := 1; i <= 5; i++ {
        wg.Add(1)
        go voter(i, candidates, vc, &wg)
    }
    
    wg.Wait()
    vc.GetResults()
}
