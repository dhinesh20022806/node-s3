package worker

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"

	fileallocator "github.com/dhinesh20022806/node-s3/app/pkg/fileAllocator"
)

func TestWorker_OpenFile(t *testing.T) {
	tmpDir := t.TempDir()

	allocator := fileallocator.NewFileAllocator(0)

	var wg sync.WaitGroup
	job := make(chan WorkerJob)

	worker := NewWorker(1, job, allocator, &wg)

	err := worker.OpenFile(tmpDir)

	if err != nil {
		t.Fatalf("OpenFile() returned error: %v", err)
	}

	if worker.currentFile == "" {
		t.Fatal("expected currentFile to be initialized")
	}

	_ = tmpDir
}

// func TestWork_OpenFile(t *testing.T) {
// 	tmpDir := t.TempDir()

// }

func TestWorker_HandleWrite(t *testing.T) {
	// tmpDir := t.TempDir()
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "write normal data",
			data: []byte("Hello World"),
		},
		{
			name: "write empty data",
			data: []byte{},
		},
		{
			name: "write large data",
			data: bytes.Repeat([]byte("A"), 1024),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			filename := filepath.Join(tmpDir, "test.data")

			var wg sync.WaitGroup
			worker := &Worker{
				currentFile: filename,
				currentSize: 0,
				wg:          &wg,
			}

			result := worker.HandleWrite(tt.data, tmpDir)

			if result.Err != nil {
				t.Fatalf("HandleWrite() error: %v", result.Err)
			}

			if result.Filename != filename {
				t.Errorf(
					"expected filename %s, got %s",
					filename,
					result.Filename,
				)
			}

			if result.Bytesize != len(tt.data) {
				t.Errorf(
					"expected bytesize %d, got %d",
					len(tt.data),
					result.Bytesize,
				)
			}

			if result.StartAddr != 0 {
				t.Errorf(
					"expected starting address 0, got %d",
					result.StartAddr,
				)
			}

			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatalf("failed to read written file: %v", err)
			}

			if !bytes.Equal(content, tt.data) {
				t.Errorf("written content does not match input")
			}
		})
	}
}

func TestWorker_HandleWrite_AppendData(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test.data")

	initialData := []byte("Hello ")
	secondData := []byte("World")

	err := os.WriteFile(filename, initialData, 0644)
	if err != nil {
		t.Fatal(err)
	}

	worker := &Worker{
		currentFile: filename,
	}

	result := worker.HandleWrite(secondData, tmpDir)

	if result.Err != nil {
		t.Fatalf("HandleWrite() error: %v", result.Err)
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	expected := append(initialData, secondData...)

	if !bytes.Equal(content, expected) {
		t.Errorf("expected %q, got %q", expected, content)
	}
}
