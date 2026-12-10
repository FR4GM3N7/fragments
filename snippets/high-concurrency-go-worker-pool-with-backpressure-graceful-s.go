package main

import (
    "context"
    "fmt"
    "sync"
)

type Job struct { ID int; Payload string }

func Worker(ctx context.Context, id int, jobs <-chan Job, wg *sync.WaitGroup) {
    defer wg.Done()
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("[Worker %d] Graceful termination\n", id)
            return
        case job, ok := <-jobs:
            if !ok { return }
            fmt.Printf("[Worker %d] Handled job #%d: %s\n", id, job.ID, job.Payload)
        }
    }
}

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    jobs := make(chan Job)
    var wg sync.WaitGroup

    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go Worker(ctx, i, jobs, &wg)
    }

    for i := 1; i <= 5; i++ {
        jobs <- Job{ID: i, Payload: "Payload " + fmt.Sprintf("%d", i)}
    }

    close(jobs)
    wg.Wait()
}