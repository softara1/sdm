package engine

// Download queues with optional scheduled start/stop, modeled on the
// documented behavior of established download managers
// (internetdownloadmanager.com/support/idm-scheduler/idm_scheduler.html):
// a queue processes its items in order with a configurable concurrency,
// a failed item moves to the end of the queue and is retried (optionally
// capped), and finished items leave the queue.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Queue is an ordered list of downloads processed as a unit.
type Queue struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	IDs           []string             `json:"ids"` // download IDs in processing order
	Running       bool                 `json:"running"`
	StartAt       *time.Time           `json:"start_at,omitempty"`    // nil = manual start only
	StopAt        *time.Time           `json:"stop_at,omitempty"`     // nil = no scheduled stop
	MaxConcurrent int                  `json:"max_concurrent"`        // 0 or 1 = one file at a time
	MaxRetries    int                  `json:"max_retries"`           // 0 = retry without limit
	RetryAfter    map[string]time.Time `json:"retry_after,omitempty"` // per-item cooldown, survives restarts

	RepeatDaily    bool     `json:"repeat_daily,omitempty"`
	RepeatTimezone string   `json:"repeat_timezone,omitempty"`
	ResumeAtNext   []string `json:"resume_at_next,omitempty"`

	retries map[string]int `json:"-"`
	stopCh  chan struct{}  `json:"-"`
	wakeCh  chan struct{}  `json:"-"`
}

// QueueInfo is a display snapshot of a queue.
type QueueInfo struct {
	ID             string
	Name           string
	Count          int
	Running        bool
	StartAt        *time.Time
	StopAt         *time.Time
	MaxConcurrent  int
	MaxRetries     int
	RepeatDaily    bool
	RepeatTimezone string
}

func (m *Manager) queuesFile() string { return filepath.Join(m.cfgDir, "queues.json") }

func (m *Manager) saveQueuesLocked() {
	data, err := json.Marshal(m.queues)
	if err != nil {
		return
	}
	tmp := m.queuesFile() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, m.queuesFile())
}

func (m *Manager) loadQueues() {
	data, err := os.ReadFile(m.queuesFile())
	if err != nil {
		return
	}
	var saved []*Queue
	if err := json.Unmarshal(data, &saved); err != nil {
		_ = os.Rename(m.queuesFile(), m.queuesFile()+".corrupt")
		return
	}
	for _, q := range saved {
		// A queue never survives a restart as running: it comes back
		// stopped, and its unfinished items wait queued for a manual or
		// scheduled start. StatusQueued items are picked up by StartAll.
		q.Running = false
		q.stopCh = nil
		q.retries = map[string]int{}
		// Drop IDs that no longer exist.
		kept := q.IDs[:0]
		for _, id := range q.IDs {
			if d := m.byID[id]; d != nil {
				// Queue membership owns its start policy. Crash recovery
				// must not bypass a stopped/future queue via ResumeInterrupted.
				if d.autoResume {
					d.autoResume = false
					d.Status = StatusQueued
				}
				kept = append(kept, id)
			}
		}
		q.IDs = kept
		m.queues = append(m.queues, q)
	}
}

// defaultQueueLocked returns (creating) the single main queue.
func (m *Manager) defaultQueueLocked() *Queue {
	for _, q := range m.queues {
		if q.ID == "main" {
			return q
		}
	}
	q := &Queue{ID: "main", Name: "الطابور الرئيسي", MaxConcurrent: 1, retries: map[string]int{}}
	m.queues = append(m.queues, q)
	return q
}

// Queues returns a snapshot of all queues.
func (m *Manager) Queues() []QueueInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []QueueInfo
	for _, q := range m.queues {
		out = append(out, QueueInfo{
			ID: q.ID, Name: q.Name, Count: len(q.IDs), Running: q.Running,
			StartAt: cloneQueueTime(q.StartAt), StopAt: cloneQueueTime(q.StopAt),
			MaxConcurrent: max(q.MaxConcurrent, 1), MaxRetries: q.MaxRetries,
			RepeatDaily: q.RepeatDaily, RepeatTimezone: q.RepeatTimezone,
		})
	}
	return out
}

// AddToQueue probes and registers a download without starting it; it sits
// queued at the end of the main queue until the queue runs.
func (m *Manager) AddToQueue(ctx context.Context, rawurl string) (*Download, error) {
	return m.AddToQueueID(ctx, rawurl, "main")
}

// AddToQueueID is AddToQueue into a specific queue. The download is
// registered first, so a wrong queue id leaves an ordinary paused row.
func (m *Manager) AddToQueueID(ctx context.Context, rawurl, qid string) (*Download, error) {
	d, err := m.add(ctx, rawurl, false)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var q *Queue
	if qid == "main" {
		q = m.defaultQueueLocked()
	} else {
		q = m.queueByIDLocked(qid)
	}
	if q == nil {
		return d, errors.New("queue not found")
	}
	q.IDs = append(q.IDs, d.ID)
	if q.wakeCh != nil {
		select {
		case q.wakeCh <- struct{}{}:
		default:
		}
	}
	m.saveQueuesLocked()
	return d, nil
}

// CreateQueue adds a named queue alongside the main one.
func (m *Manager) CreateQueue(name string) (QueueInfo, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return QueueInfo{}, errors.New("queue name is empty")
	}
	if len([]rune(name)) > 60 {
		return QueueInfo{}, errors.New("queue name too long")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	q := &Queue{ID: "q-" + newID(), Name: name, MaxConcurrent: 1, retries: map[string]int{}}
	m.queues = append(m.queues, q)
	m.saveQueuesLocked()
	return QueueInfo{ID: q.ID, Name: q.Name, MaxConcurrent: 1}, nil
}

// ScheduleQueue sets (or clears) the queue's start/stop times.
func (m *Manager) ScheduleQueue(id string, startAt, stopAt *time.Time, maxConcurrent, maxRetries int) error {
	return m.scheduleQueueRule(id, startAt, stopAt, maxConcurrent, maxRetries, nil, "")
}

// ScheduleQueueDaily updates times and recurrence atomically. Invalid input
// leaves the prior rule untouched, including when its runner is armed.
func (m *Manager) ScheduleQueueDaily(id string, startAt, stopAt *time.Time, maxConcurrent, maxRetries int, daily bool, timezone string) error {
	return m.scheduleQueueRule(id, startAt, stopAt, maxConcurrent, maxRetries, &daily, timezone)
}

func (m *Manager) scheduleQueueRule(id string, startAt, stopAt *time.Time, maxConcurrent, maxRetries int, daily *bool, timezone string) error {
	if err := validateQueueOptions(max(maxConcurrent, 1), maxRetries); err != nil {
		return err
	}
	if maxConcurrent < 0 {
		return errors.New("invalid concurrent download count")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	q := m.queueByIDLocked(id)
	if q == nil && id == "main" {
		q = m.defaultQueueLocked()
	}
	if q == nil {
		return errors.New("queue not found")
	}
	repeat, zone := q.RepeatDaily, q.RepeatTimezone
	if daily != nil {
		repeat, zone = *daily, timezone
	}
	if daily == nil && startAt == nil {
		repeat = false
	}
	if repeat {
		if err := validateDailyWindow(startAt, stopAt, zone); err != nil {
			return err
		}
	}
	q.RepeatDaily, q.RepeatTimezone = repeat, zone
	if !repeat {
		q.ResumeAtNext = nil
	}
	q.StartAt, q.StopAt = cloneQueueTime(startAt), cloneQueueTime(stopAt)
	q.MaxConcurrent, q.MaxRetries = maxConcurrent, maxRetries
	m.saveQueuesLocked()
	wakeQueueLocked(q)
	return nil
}

func cloneQueueTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := *t
	return &v
}

func wakeQueueLocked(q *Queue) {
	if q.wakeCh != nil {
		select {
		case q.wakeCh <- struct{}{}:
		default:
		}
	}
}

// ConfigureQueue changes only processing limits, never scheduling or membership.
// In-flight downloads finish normally when concurrency is reduced. The new
// limit governs the next launch. Zero retries preserves unlimited retry mode.
func (m *Manager) ConfigureQueue(id string, maxConcurrent, maxRetries int) error {
	if err := validateQueueOptions(maxConcurrent, maxRetries); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	q := m.queueByIDLocked(id)
	if q == nil && id == "main" {
		q = m.defaultQueueLocked()
	}
	if q == nil {
		return errors.New("queue not found")
	}
	q.MaxConcurrent, q.MaxRetries = maxConcurrent, maxRetries
	m.saveQueuesLocked()
	// A larger limit must be useful immediately, even if every active
	// file is stalled waiting for its server. The runner rechecks capacity.
	if q.wakeCh != nil {
		select {
		case q.wakeCh <- struct{}{}:
		default:
		}
	}
	return nil
}

func validateQueueOptions(concurrent, retries int) error {
	if concurrent < 1 || concurrent > 8 {
		return errors.New("concurrent downloads must be between 1 and 8")
	}
	if retries < 0 || retries > 99 {
		return errors.New("retries must be between 0 and 99")
	}
	return nil
}

// dstatus reads a download's status under its own lock.
func dstatus(d *Download) Status {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Status
}

func (m *Manager) queueByIDLocked(id string) *Queue {
	for _, q := range m.queues {
		if q.ID == id {
			return q
		}
	}
	return nil
}

// StartQueue starts processing now, or arms the scheduled start. A queue
// with only a future StartAt reports Running and waits for its time.
func (m *Manager) StartQueue(id string) error {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return errors.New("manager is closed")
	}
	q := m.queueByIDLocked(id)
	if q == nil {
		m.mu.Unlock()
		return errors.New("queue not found")
	}
	if q.Running {
		m.mu.Unlock()
		return nil
	}
	q.Running = true
	q.stopCh = make(chan struct{})
	q.wakeCh = make(chan struct{}, 1)
	stopCh := q.stopCh
	m.saveQueuesLocked()
	m.wg.Add(1) // Close cannot begin Wait before this runner is counted.
	m.mu.Unlock()

	go func() {
		defer m.wg.Done()
		defer m.finishQueue(q, false)
		for {
			// A closed/expired window never catches up old runs in a burst.
			m.mu.Lock()
			if q.RepeatDaily && q.StopAt != nil && !time.Now().Before(*q.StopAt) {
				advanceDailyQueue(q, time.Now())
				m.saveQueuesLocked()
			}
			m.mu.Unlock()
			if !m.waitQueueStart(q, stopCh) {
				return
			}
			m.resumeScheduledQueue(q)
			m.runQueue(q, stopCh)
			select {
			case <-stopCh:
				return
			default:
			}
			m.mu.Lock()
			repeat := q.RepeatDaily
			if repeat {
				advanceDailyQueue(q, time.Now())
				m.saveQueuesLocked()
			}
			m.mu.Unlock()
			if !repeat {
				return
			}
		}
	}()
	return nil
}

// waitQueueStart recomputes both deadlines after an edit. A stop deadline
// also applies while waiting for a future start, not just during downloads.
func (m *Manager) waitQueueStart(q *Queue, stopCh chan struct{}) bool {
	for {
		select {
		case <-stopCh:
			return false
		default:
		}
		m.mu.Lock()
		start, stop := cloneQueueTime(q.StartAt), cloneQueueTime(q.StopAt)
		m.mu.Unlock()
		now := time.Now()
		if stop != nil && !now.Before(*stop) {
			return false
		}
		if start == nil || !now.Before(*start) {
			return true
		}
		deadline := *start
		if stop != nil && stop.Before(deadline) {
			deadline = *stop
		}
		timer := time.NewTimer(time.Until(deadline))
		select {
		case <-timer.C:
		case <-q.wakeCh:
			timer.Stop()
		case <-stopCh:
			timer.Stop()
			return false
		}
	}
}

// StopQueue halts a running or armed queue. In-flight downloads are
// paused; their progress stays on disk.
func (m *Manager) StopQueue(id string) {
	m.mu.Lock()
	q := m.queueByIDLocked(id)
	if q == nil || !q.Running {
		m.mu.Unlock()
		return
	}
	if ch := q.stopCh; ch != nil {
		// All closers hold m.mu, so concurrent Stop/Close cannot double-close.
		select {
		case <-ch:
		default:
			close(ch)
		}
	}
	m.mu.Unlock()
}

// finishQueue marks the queue stopped and persists.
func (m *Manager) finishQueue(q *Queue, _ bool) {
	m.mu.Lock()
	q.Running = false
	q.stopCh = nil
	m.saveQueuesLocked()
	m.mu.Unlock()
}

// runQueue processes items in order with bounded concurrency until the
// queue drains, its stop time arrives, or it is stopped.
func (m *Manager) runQueue(q *Queue, stopCh chan struct{}) {
	doneCh := make(chan string, 64)
	inflight := map[string]bool{}

	// Re-arm the stop timer each pass so edits and cleared deadlines take
	// effect while active files or cooldowns are waiting.
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	for {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		var stopTimer <-chan time.Time
		m.mu.Lock()
		if q.StopAt != nil {
			timer.Reset(max(time.Until(*q.StopAt), 0))
			stopTimer = timer.C
		}
		if q.StopAt != nil && !time.Now().Before(*q.StopAt) {
			m.mu.Unlock()
			// Scheduled stop halts in-flight items too, like the
			// documented reference behavior; progress stays on disk.
			m.pauseScheduledQueue(q, inflight)
			return
		}
		maxC := max(q.MaxConcurrent, 1)
		// Next actionable item in queue order.
		var next *Download
		var retryAt time.Time
		for _, id := range q.IDs {
			if inflight[id] {
				continue
			}
			if d := m.byID[id]; d != nil && dstatus(d) == StatusQueued {
				if at := q.RetryAfter[id]; time.Now().Before(at) {
					if retryAt.IsZero() || at.Before(retryAt) {
						retryAt = at
					}
					continue // a failed item must not block healthy queue items
				}
				next = d
				break
			}
		}
		// Drop done/removed IDs from the queue (one-time semantics).
		kept := q.IDs[:0]
		for _, id := range q.IDs {
			d := m.byID[id]
			if d != nil && (dstatus(d) == StatusQueued || inflight[id]) {
				kept = append(kept, id)
			}
		}
		q.IDs = kept
		m.saveQueuesLocked()
		m.mu.Unlock()

		if next == nil {
			if len(inflight) == 0 {
				if retryAt.IsZero() {
					return
				} // drained
				// Wait without holding the manager lock. Stop/close and the
				// scheduled stop remain responsive during the cooldown.
				t := time.NewTimer(time.Until(retryAt))
				select {
				case <-t.C:
				case <-q.wakeCh:
					t.Stop()
				case <-stopCh:
					t.Stop()
					return
				case <-stopTimer:
					t.Stop()
					return
				}
				continue
			}
			// Wait for one in-flight item to settle.
			select {
			case id := <-doneCh:
				m.settleQueueItem(q, id, inflight, doneCh)
			case <-q.wakeCh:
				// Membership or processing limits changed; recompute.
			case <-stopCh:
				m.pauseIDs(inflight)
				return
			case <-stopTimer:
				m.pauseScheduledQueue(q, inflight)
				return
			}
			continue
		}
		if len(inflight) >= maxC {
			select {
			case id := <-doneCh:
				m.settleQueueItem(q, id, inflight, doneCh)
			case <-q.wakeCh:
				// Membership or processing limits changed; recompute.
			case <-stopCh:
				m.pauseIDs(inflight)
				return
			case <-stopTimer:
				m.pauseScheduledQueue(q, inflight)
				return
			}
			continue
		}
		inflight[next.ID] = true
		go func(d *Download) {
			_ = m.Start(d.ID) // Start returns when the runner is launched
			// Wait for the download to leave StatusRunning.
			for {
				time.Sleep(100 * time.Millisecond)
				if dstatus(d) != StatusRunning {
					break
				}
				select {
				case <-stopCh:
					return // StopQueue pauses via pauseIDs
				default:
				}
			}
			doneCh <- d.ID
		}(next)
	}
}

// settleQueueItem handles a finished queue item: done items leave the
// queue; errored items retry at the end of the queue within MaxRetries
// (0 = unlimited, mirroring the documented reference behavior); items
// the user paused stay out of the queue.
func (m *Manager) settleQueueItem(q *Queue, id string, inflight map[string]bool, doneCh chan string) {
	delete(inflight, id)
	m.mu.Lock()
	defer m.mu.Unlock()
	d := m.byID[id]
	if d == nil {
		return
	}
	switch dstatus(d) {
	case StatusDone:
		delete(q.RetryAfter, id)
		// leaves the queue on the next drain pass
	case StatusError:
		if q.retries == nil {
			q.retries = map[string]int{}
		}
		q.retries[id]++
		if q.MaxRetries > 0 && q.retries[id] > q.MaxRetries {
			delete(q.RetryAfter, id)
			break // stays StatusError, out of rotation
		}
		d.mu.Lock()
		d.Status = StatusQueued
		d.mu.Unlock()
		if q.RetryAfter == nil {
			q.RetryAfter = make(map[string]time.Time)
		}
		q.RetryAfter[id] = time.Now().Add(30 * time.Second)
		// move to the end
		var rest []string
		for _, x := range q.IDs {
			if x != id {
				rest = append(rest, x)
			}
		}
		q.IDs = append(rest, id)
	case StatusPaused:
		// user paused it: remove from queue rotation
		var rest []string
		for _, x := range q.IDs {
			if x != id {
				rest = append(rest, x)
			}
		}
		q.IDs = rest
	}
	m.saveQueuesLocked()
}

func (m *Manager) pauseIDs(inflight map[string]bool) {
	for id := range inflight {
		m.pauseDownload(id, false)
	}
}
