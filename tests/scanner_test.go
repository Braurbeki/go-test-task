package scanner_test

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	scanner "task/internal"
)

const (
	root1 = "/tmp/scan_a"
	root2 = "/tmp/scan_b"
	root3 = "/tmp/scan_c"
)

func TestBasicScan(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)
	time.Sleep(500 * time.Millisecond)
	s.Stop()
	s.Wait()

	if len(s.List()) == 0 {
		t.Error("no entries collected")
	}
}

func TestParallelScannersIsolated(t *testing.T) {
	s1 := scanner.NewScanner()
	s2 := scanner.NewScanner()
	s3 := scanner.NewScanner()

	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); s1.Start(root1) }()
	go func() { defer wg.Done(); s2.Start(root2) }()
	go func() { defer wg.Done(); s3.Start(root3) }()
	wg.Wait()

	time.Sleep(500 * time.Millisecond)

	s1.Stop()
	s2.Stop()
	s3.Stop()
	s1.Wait()
	s2.Wait()
	s3.Wait()

	if len(s1.List()) == 0 {
		t.Error("s1 collected no entries")
	}
	if len(s2.List()) == 0 {
		t.Error("s2 collected no entries")
	}
	if len(s3.List()) == 0 {
		t.Error("s3 collected no entries")
	}
	for _, f := range s1.List() {
		if f.Root != root1 {
			t.Errorf("s1 entry has wrong root %q", f.Root)
		}
	}
	for _, f := range s2.List() {
		if f.Root != root2 {
			t.Errorf("s2 entry has wrong root %q", f.Root)
		}
	}
	for _, f := range s3.List() {
		if f.Root != root3 {
			t.Errorf("s3 entry has wrong root %q", f.Root)
		}
	}
}

func TestConcurrentReadsDoNotPanic(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			deadline := time.After(800 * time.Millisecond)
			for {
				select {
				case <-deadline:
					return
				default:
					s.List()
					s.FileCount()
				}
			}
		}()
	}
	wg.Wait()
	s.Stop()
	s.Wait()
}

func TestRaceDetectorCatchesConcurrentMapAccess(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)

	var ops int64
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				c := s.FileCount()
				s.List()
				atomic.AddInt64(&ops, 1)
				if c > 200 {
					return
				}
				time.Sleep(time.Microsecond)
			}
		}()
	}
	wg.Wait()
	s.Stop()
	s.Wait()

	if atomic.LoadInt64(&ops) == 0 {
		t.Error("no operations completed")
	}
}

func TestNoDeadlockUnderLoad(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s := scanner.NewScanner()
		s.Start(root1)
		time.Sleep(300 * time.Millisecond)
		s.Stop()
		s.Wait()
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("deadlock: Stop/Wait did not return")
	}
}

func TestStopReturnsBounded(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)
	time.Sleep(50 * time.Millisecond)

	returned := make(chan struct{})
	go func() {
		defer close(returned)
		s.Stop()
		s.Wait()
	}()

	select {
	case <-returned:
	case <-time.After(6 * time.Second):
		t.Fatal("Stop/Wait did not return within deadline")
	}
}

func TestNoPanicAfterStop(t *testing.T) {
	for i := 0; i < 6; i++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic on iteration %d: %v", i, r)
				}
			}()
			s := scanner.NewScanner()
			s.Start(root1)
			time.Sleep(15 * time.Millisecond)
			s.Stop()
			s.Wait()
		}()
	}
}

func TestStringStability(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)
	time.Sleep(300 * time.Millisecond)

	snap := s.List()
	if len(snap) == 0 {
		t.Skip("no entries collected yet")
	}

	captured := make([]string, len(snap))
	for i, f := range snap {
		captured[i] = string([]byte(f.Path))
	}

	time.Sleep(300 * time.Millisecond)

	for i, f := range snap {
		got := string([]byte(f.Path))
		if got != captured[i] {
			t.Errorf("path[%d] mutated after capture: now %q was %q", i, got, captured[i])
		}
	}

	s.Stop()
	s.Wait()
}

func TestDataCorrectnessAfterStop(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)
	time.Sleep(500 * time.Millisecond)
	s.Stop()
	s.Wait()

	for _, f := range s.List() {
		if f.Root != root1 {
			t.Errorf("wrong root: got %q", f.Root)
		}
		if !strings.HasPrefix(f.Path, root1) {
			t.Errorf("path %q not under root %q", f.Path, root1)
		}
		if f.Size < 0 {
			t.Error("negative size")
		}
		if got, ok := s.Get(f.Path); ok {
			if got.Path != f.Path || got.Root != f.Root || got.Size != f.Size {
				t.Error("Get and List returned inconsistent data for same path")
			}
		}
	}
}

func TestParallelScansNoDeadlock(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s1 := scanner.NewScanner()
		s2 := scanner.NewScanner()
		s3 := scanner.NewScanner()

		var wg sync.WaitGroup
		wg.Add(3)
		go func() { defer wg.Done(); s1.Start(root1) }()
		go func() { defer wg.Done(); s2.Start(root2) }()
		go func() { defer wg.Done(); s3.Start(root3) }()
		wg.Wait()

		time.Sleep(200 * time.Millisecond)
		s1.Stop()
		s2.Stop()
		s3.Stop()
		s1.Wait()
		s2.Wait()
		s3.Wait()
	}()

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("parallel scans deadlocked")
	}
}

func TestMultipleStartStopCycles(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 5; i++ {
			s := scanner.NewScanner()
			s.Start(root1)
			s.Stop()
			s.Wait()
		}
	}()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("repeated start/stop cycles hung")
	}
}

func TestConcurrentGetAndList(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)

	var found int64
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			deadline := time.After(600 * time.Millisecond)
			for {
				select {
				case <-deadline:
					return
				default:
					for _, f := range s.List() {
						if _, ok := s.Get(f.Path); ok {
							atomic.AddInt64(&found, 1)
						}
					}
				}
			}
		}()
	}
	wg.Wait()
	s.Stop()
	s.Wait()

	if atomic.LoadInt64(&found) == 0 {
		t.Error("no entries matched between Get and List")
	}
}

func TestFileCountGrowsDuringScan(t *testing.T) {
	s := scanner.NewScanner()
	s.Start(root1)

	var prev int
	stall := 0
	deadline := time.After(4 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("file count never grew past threshold")
		default:
			c := s.FileCount()
			if c > prev {
				prev = c
				stall = 0
			} else {
				stall++
			}
			if prev > 500 {
				s.Stop()
				s.Wait()
				return
			}
			if stall > 2000 {
				t.Fatalf("file count stalled at %d", prev)
			}
			time.Sleep(time.Millisecond)
		}
	}
}

func TestWaitReturnsOnNaturalCompletion(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s := scanner.NewScanner()
		s.Start(root1)
		s.Wait()
	}()

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Wait() did not return after natural scan completion")
	}
}

func TestPauseStopsIndexing(t *testing.T) {
	s := scanner.NewScanner()
	s.Pause() // pause before start so the C worker blocks on the very first callback
	s.Start(root1)
	time.Sleep(300 * time.Millisecond)

	if c := s.FileCount(); c > 0 {
		t.Errorf("Pause did not suppress indexing: got %d files while paused", c)
	}

	s.Unpause()
	deadline := time.After(4 * time.Second)
	for s.FileCount() == 0 {
		select {
		case <-deadline:
			t.Fatal("Unpause did not resume indexing within deadline")
		default:
			time.Sleep(5 * time.Millisecond)
		}
	}

	s.Stop()
	s.Wait()
}

func TestPauseDoesNotDeadlock(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s := scanner.NewScanner()
		s.Start(root1)
		time.Sleep(50 * time.Millisecond)
		s.Pause()
		time.Sleep(50 * time.Millisecond)
		s.Stop()
		s.Wait()
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Stop/Wait deadlocked while scanner was paused")
	}
}

func TestParallelScannersCountIndependent(t *testing.T) {
	s1 := scanner.NewScanner()
	s2 := scanner.NewScanner()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); s1.Start(root1) }()
	go func() { defer wg.Done(); s2.Start(root2) }()
	wg.Wait()

	time.Sleep(600 * time.Millisecond)

	s1.Stop()
	s2.Stop()
	s1.Wait()
	s2.Wait()

	c1 := s1.FileCount()
	c2 := s2.FileCount()
	total := s1.FileCount() + s2.FileCount()

	if c1 == 0 {
		t.Error("s1 indexed nothing")
	}
	if c2 == 0 {
		t.Error("s2 indexed nothing")
	}
	if total != c1+c2 {
		t.Errorf("counts inconsistent: %d + %d != %d", c1, c2, total)
	}
}
