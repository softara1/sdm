package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestScheduleLiveStartCanMoveEarlierAndLater(t *testing.T) {
	for _, later := range []bool{false, true} {
		t.Run(map[bool]string{false: "earlier", true: "later"}[later], func(t *testing.T) {
			m := newQueueTestManager(t)
			srv := rangeServer(testData(4096), "scheduled.bin")
			defer srv.Close()
			d, e := m.AddToQueue(context.Background(), srv.URL)
			if e != nil {
				t.Fatal(e)
			}
			start := time.Now().Add(3 * time.Second)
			if later {
				start = time.Now().Add(250 * time.Millisecond)
			}
			if e = m.ScheduleQueue("main", &start, nil, 1, 1); e != nil {
				t.Fatal(e)
			}
			if e = m.StartQueue("main"); e != nil {
				t.Fatal(e)
			}
			time.Sleep(60 * time.Millisecond)
			changed := time.Now().Add(80 * time.Millisecond)
			if later {
				changed = time.Now().Add(500 * time.Millisecond)
			}
			if e = m.ScheduleQueue("main", &changed, nil, 1, 1); e != nil {
				t.Fatal(e)
			}
			if later {
				time.Sleep(300 * time.Millisecond)
				if s := dstatus(d); s != StatusQueued {
					t.Fatalf("started at obsolete time: %v", s)
				}
			}
			waitForStatus(t, m, d.ID, StatusDone, time.Second)
		})
	}
}

func TestSchedulePastStopPreventsFutureStart(t *testing.T) {
	m := newQueueTestManager(t)
	srv := rangeServer(testData(4096), "never.bin")
	defer srv.Close()
	d, e := m.AddToQueue(context.Background(), srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now().Add(2 * time.Second)
	stop := time.Now().Add(100 * time.Millisecond)
	if e = m.ScheduleQueue("main", &start, &stop, 1, 1); e != nil {
		t.Fatal(e)
	}
	if e = m.StartQueue("main"); e != nil {
		t.Fatal(e)
	}
	time.Sleep(250 * time.Millisecond)
	if m.Queues()[0].Running {
		t.Fatal("expired stop must end future-start wait")
	}
	if dstatus(d) != StatusQueued {
		t.Fatal("download started after stop")
	}
}

func TestScheduleStartRejectsClosedManagerAndConcurrentStop(t *testing.T) {
	m := newQueueTestManager(t)
	start := time.Now().Add(time.Hour)
	if e := m.ScheduleQueue("main", &start, nil, 1, 0); e != nil {
		t.Fatal(e)
	}
	if e := m.StartQueue("main"); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); m.StopQueue("main") }()
	}
	wg.Wait()
	m.Close()
	if e := m.StartQueue("main"); e == nil {
		t.Fatal("closed manager started queue")
	}
}

func TestScheduleLiveStopRearmsAndClears(t *testing.T) {
	for _, clear := range []bool{false, true} {
		t.Run(map[bool]string{false: "earlier", true: "clear"}[clear], func(t *testing.T) {
			m := newQueueTestManager(t)
			m.Segments = 1
			started := make(chan struct{}, 1)
			release := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "1024")
				if r.Method == http.MethodHead {
					return
				}
				started <- struct{}{}
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
				w.Write(make([]byte, 1024))
			}))
			defer srv.Close()
			defer m.Close()
			d, e := m.AddToQueue(context.Background(), srv.URL)
			if e != nil {
				t.Fatal(e)
			}
			stop := time.Now().Add(3 * time.Second)
			if clear {
				stop = time.Now().Add(300 * time.Millisecond)
			}
			if e = m.ScheduleQueue("main", nil, &stop, 1, 1); e != nil {
				t.Fatal(e)
			}
			if e = m.StartQueue("main"); e != nil {
				t.Fatal(e)
			}
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("file never started")
			}
			changed := time.Now().Add(100 * time.Millisecond)
			next := &changed
			if clear {
				next = nil
			}
			if e = m.ScheduleQueue("main", nil, next, 1, 1); e != nil {
				t.Fatal(e)
			}
			if clear {
				time.Sleep(450 * time.Millisecond)
				if dstatus(d) != StatusRunning {
					t.Fatalf("cleared stop still fired: %s", dstatus(d))
				}
				close(release)
				waitForStatus(t, m, d.ID, StatusDone, time.Second)
			} else {
				waitForStatus(t, m, d.ID, StatusPaused, time.Second)
			}
		})
	}
}

func TestScheduleDoesNotRetainCallerTimePointer(t *testing.T) {
	m := newQueueTestManager(t)
	start := time.Now().Add(time.Hour)
	want := start
	if e := m.ScheduleQueue("main", &start, nil, 1, 0); e != nil {
		t.Fatal(e)
	}
	start = start.Add(time.Hour)
	if !m.Queues()[0].StartAt.Equal(want) {
		t.Fatal("schedule changed through caller pointer")
	}
}
