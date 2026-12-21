// Package tests Benchmark test in
package tests

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"sync"
	"testing"

	"github.com/dhinesh20022806/node-s3/app/pkg/dispatcher"
	fileallocator "github.com/dhinesh20022806/node-s3/app/pkg/fileAllocator"
	"github.com/dhinesh20022806/node-s3/app/pkg/worker"
	"github.com/dhinesh20022806/node-s3/app/pkg/workerpool"
)

// Single Threaded Write Object

var mu sync.Mutex

func SingleThreadWriteObject(data []byte) {

	mu.Lock()
	defer mu.Unlock()

	file, err := os.OpenFile("./abc", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	defer func() {
		err = file.Close()

	}()

	if err != nil {

	}

	file.Write(data)
}

func BenchmarkSingleThread(b *testing.B) {

	resp, err := http.Get("https://go.dev/blog/go-brand/Go-Logo/PNG/Go-Logo_LightBlue.png")

	if err != nil {
		b.Fatalf("failed to download image: %v", err)
	}

	defer resp.Body.Close()

	buffer, err := io.ReadAll(resp.Body)
	if err != nil {
		b.Fatalf("failed to read response: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			SingleThreadWriteObject(buffer)
		}
	})
}

func BenchmarkMultiThread(b *testing.B) {

	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	resp, err := http.Get("https://go.dev/blog/go-brand/Go-Logo/PNG/Go-Logo_LightBlue.png")

	if err != nil {
		b.Fatalf("failed to download image: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b.Fatalf("unexpected http requests: %s", resp.Status)
	}

	buffer, err := io.ReadAll(resp.Body)
	if err != nil {
		b.Fatalf("failed to read response: %v", err)
	}

	fileAlloc := fileallocator.NewFileAllocator(0)

	no_worker := runtime.GOMAXPROCS(0)

	workerPool := workerpool.NewWorkerPool(8, no_worker, fileAlloc)
	workerPool.Start("./data")
	dispatcher.NewDispatcher(workerPool)

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			job := worker.WorkerJob{
				Data:   buffer,
				Result: make(chan worker.WriteResult, 1),
			}

			ctx := context.Background()

			dispatcher.DisPatcher.Submit(ctx, job)

			result := <-job.Result
			_ = result.Filename
		}
	})

}
