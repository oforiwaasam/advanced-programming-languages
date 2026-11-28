package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	numWorkers    = 4
	numTasks      = 10
	badTaskID     = 5 // gets an empty payload on purpose
	producerDelay = 200 * time.Millisecond
	logFileName   = "app.log"
)

// Command-line flags let us run the demo scenarios without editing code.
var (
	outputFile = flag.String("out", "results.txt", "path of the results file")
	timeout    = flag.Duration("timeout", 30*time.Second, "overall time limit for the run")
	slow       = flag.Bool("slow", false, "make every task take 5s (timeout demo)")
)

// logger is goroutine-safe, so workers can log concurrently without a lock.
var logger = log.New(os.Stdout, "", log.Ltime)

// failedTotal is shared by all workers. An atomic counter avoids needing a
// mutex for a single number.
var failedTotal atomic.Int64

func logInfo(format string, args ...any)   { logger.Printf("INFO "+format, args...) }
func logWarn(format string, args ...any)   { logger.Printf("WARNING "+format, args...) }
func logSevere(format string, args ...any) { logger.Printf("SEVERE "+format, args...) }

// Task is one unit of work. Workers receive copies through the channel, so
// no two goroutines ever share the same Task value.
type Task struct {
	ID      int
	Payload string
}

func (t Task) String() string {
	return fmt.Sprintf("Task{id=%d, payload='%s'}", t.ID, t.Payload)
}

// ResultsWriter is the shared output. Unlike the task queue (a channel), this
// is shared memory, so it is protected by a mutex.
type ResultsWriter struct {
	mu      sync.Mutex
	file    *os.File
	writer  *bufio.Writer
	results []string
	seen    map[int]bool // task ids already saved, to catch duplicates
}

// NewResultsWriter opens the output file. Go has no exceptions, so failure
// comes back as an error value the caller must check.
func NewResultsWriter(path string) (*ResultsWriter, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &ResultsWriter{
		file:   f,
		writer: bufio.NewWriter(f),
		seen:   make(map[int]bool),
	}, nil
}

// Write saves one result. defer guarantees the mutex is released on every
// return path, including the early error returns.
func (rw *ResultsWriter) Write(taskID int, result string) error {
	rw.mu.Lock()
	defer rw.mu.Unlock()

	if rw.seen[taskID] {
		return fmt.Errorf("duplicate result for task %d", taskID)
	}
	if _, err := rw.writer.WriteString(result + "\n"); err != nil {
		return fmt.Errorf("writing result: %w", err)
	}
	if err := rw.writer.Flush(); err != nil {
		return fmt.Errorf("flushing result: %w", err)
	}
	// Recorded only after the file write succeeded, so the in-memory list
	// always matches what is on disk.
	rw.seen[taskID] = true
	rw.results = append(rw.results, result)
	return nil
}

func (rw *ResultsWriter) Count() int {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	return len(rw.results)
}

// Results returns a copy so callers cannot modify the list without the lock.
func (rw *ResultsWriter) Results() []string {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	return append([]string(nil), rw.results...)
}

func (rw *ResultsWriter) Close() error {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	if err := rw.writer.Flush(); err != nil {
		rw.file.Close()
		return err
	}
	return rw.file.Close()
}

// receive takes the next task from the channel. The first select with a
// default case is a non-blocking check: if nothing is ready, we log that the
// worker is waiting, then block until a task arrives or the context is
// cancelled. ok is false when the channel has been closed and drained.
func receive(ctx context.Context, tasks <-chan Task, name string) (task Task, ok bool, err error) {
	select {
	case task, ok = <-tasks:
		return task, ok, nil
	default:
	}

	logInfo("[%s] waiting: queue empty", name)
	select {
	case task, ok = <-tasks:
		return task, ok, nil
	case <-ctx.Done():
		return Task{}, false, ctx.Err()
	}
}

// process simulates work. It only computes: no channels or files here.
// Waiting on ctx.Done() alongside the timer is Go's version of Java's
// interruptible Thread.sleep.
func process(ctx context.Context, workerID int, task Task) (string, error) {
	if task.Payload == "" {
		return "", fmt.Errorf("task %d has no payload", task.ID)
	}

	delay := time.Duration(100+rand.Intn(400)) * time.Millisecond
	if *slow {
		delay = 5 * time.Second
	}
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	return fmt.Sprintf("Worker-%d processed Task %d: %s",
		workerID, task.ID, strings.ToUpper(task.Payload)), nil
}

// worker runs as a goroutine until the tasks channel is closed and empty,
// or until the context is cancelled.
func worker(ctx context.Context, id int, tasks <-chan Task, rw *ResultsWriter, wg *sync.WaitGroup) {
	// Deferred calls run in reverse order: "completed" is logged first,
	// then the WaitGroup is told this worker is done.
	defer wg.Done()

	name := fmt.Sprintf("Worker-%d", id)
	processed, failed := 0, 0
	logInfo("[%s] started", name)
	defer func() {
		logInfo("[%s] completed (processed %d, failed %d)", name, processed, failed)
	}()

	for {
		task, ok, err := receive(ctx, tasks, name)
		if err != nil {
			logWarn("[%s] interrupted, stopping", name)
			return
		}
		if !ok {
			// Closing the channel is Go's equivalent of the poison pill.
			logInfo("[%s] queue closed, stopping", name)
			return
		}

		result, err := process(ctx, id, task)
		if err != nil {
			if ctx.Err() != nil { // cancelled or timed out: stop, don't continue
				logWarn("[%s] interrupted, stopping", name)
				return
			}
			// Per-task error: log it and move on to the next task.
			failed++
			failedTotal.Add(1)
			logSevere("[%s] failed on task %d: %v", name, task.ID, err)
			continue
		}

		if err := rw.Write(task.ID, result); err != nil {
			failed++
			failedTotal.Add(1)
			logSevere("[%s] could not save result for task %d: %v", name, task.ID, err)
			continue
		}
		processed++
		logInfo("[%s] finished %v", name, task)
	}
}

func printSummary(added int, rw *ResultsWriter) {
	written := rw.Count()
	failed := int(failedTotal.Load())
	unfinished := added - written - failed

	logInfo("[Main] ---- Summary ----")
	logInfo("[Main] Tasks added:     %d", added)
	logInfo("[Main] Results written: %d", written)
	logInfo("[Main] Failed tasks:    %d", failed)
	logInfo("[Main] Unfinished:      %d", unfinished)
	if unfinished == 0 {
		logInfo("[Main] Check passed: every task accounted for, no duplicates")
	} else {
		logWarn("[Main] Check: %d task(s) never finished (timeout or shutdown)", unfinished)
	}
	for _, r := range rw.Results() {
		logInfo("[Main]   %s", r)
	}
}

// run does the real work and returns an error instead of exiting, so every
// defer inside it still runs.
func run() error {
	rw, err := NewResultsWriter(*outputFile)
	if err != nil {
		return err
	}
	logInfo("[ResultsWriter] Opened output file: %s", *outputFile)
	defer func() {
		if err := rw.Close(); err != nil {
			logSevere("[ResultsWriter] Error closing output file: %v", err)
			return
		}
		logInfo("[ResultsWriter] Closed output file")
	}()

	// The context carries the time limit to every goroutine.
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	go func() {
		<-ctx.Done()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			logSevere("[Main] Timed out waiting for workers; telling them to stop")
		}
	}()

	// The buffered channel IS the shared queue. Channels are already
	// thread-safe, so no lock or addTask/getTask class is needed.
	tasks := make(chan Task, numTasks)

	var wg sync.WaitGroup
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, tasks, rw, &wg)
	}

	// Producer: runs in main's goroutine. The pause lets workers drain the
	// queue and block, which makes the "waiting" lines show up.
	added := 0
produce:
	for i := 1; i <= numTasks; i++ {
		t := Task{ID: i, Payload: fmt.Sprintf("data-%d", i)}
		if i == badTaskID {
			t.Payload = "" // invalid on purpose, to exercise error handling
		}
		select {
		case tasks <- t:
			added++
		case <-ctx.Done():
			break produce
		}
		time.Sleep(producerDelay)
	}

	// Tell workers there is no more work. Each one drains what is left, sees
	// the closed channel and exits.
	close(tasks)

	wg.Wait() // blocks until every worker has called Done
	printSummary(added, rw)
	return nil
}

func setupLogging() (cleanup func()) {
	f, err := os.Create(logFileName)
	if err != nil {
		logWarn("[Main] Could not open log file, using console only: %v", err)
		return func() {}
	}
	logger = log.New(io.MultiWriter(os.Stdout, f), "", log.Ltime)
	return func() { f.Close() }
}

func main() {
	flag.Parse()
	cleanup := setupLogging()

	err := run()
	if err != nil {
		logSevere("[Main] File error, shutting down: %v", err)
	}
	cleanup()
	if err != nil {
		os.Exit(1)
	}
}