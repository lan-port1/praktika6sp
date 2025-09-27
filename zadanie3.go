package main

import (
    "fmt"
    "sync"
    "time"
)

type Task struct {
    ID   int
    Name string
}

type Queue struct {
    tasks []Task
    mu    sync.Mutex
}

func (q *Queue) Add(task Task) {
    q.mu.Lock()
    defer q.mu.Unlock()
    q.tasks = append(q.tasks, task)
    fmt.Printf("добавлена: %s\n", task.Name)
}

func (q *Queue) Get() (Task, bool) {
    q.mu.Lock()
    defer q.mu.Unlock()
    
    if len(q.tasks) == 0 {
        return Task{}, false
    }
    
    task := q.tasks[0]
    q.tasks = q.tasks[1:]
    return task, true
}

func worker(id int, queue *Queue, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for {
        task, ok := queue.Get()
        if !ok {
            fmt.Printf("работник %d: задач нет\n", id)
            return
        }
        
        fmt.Printf("работник %d начал: %s\n", id, task.Name)
        time.Sleep(500 * time.Millisecond)
        fmt.Printf("работник %d закончил: %s\n", id, task.Name)
    }
}

func main() {
    queue := &Queue{}
    var wg sync.WaitGroup

    for i := 1; i <= 5; i++ {
        queue.Add(Task{ID: i, Name: fmt.Sprintf("задача-%d", i)})
    }

    for i := 1; i <= 2; i++ {
        wg.Add(1)
        go worker(i, queue, &wg)
    }
    
    wg.Wait()
    fmt.Println("все задачи обработаны")
}
