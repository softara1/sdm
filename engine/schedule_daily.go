package engine

import (
	"errors"
	"time"
	_ "time/tzdata" // Daily rules must work on Windows without system IANA files.
)

// SetQueueDaily changes the recurrence rule without starting the queue.
// StartQueue explicitly arms it. StopQueue disarms it but keeps the rule.
// Restart restores the rule stopped, never as an unapproved background run.
func (m *Manager) SetQueueDaily(id string, enabled bool, timezone string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	q := m.queueByIDLocked(id)
	if q == nil {
		return errors.New("queue not found")
	}
	if enabled {
		if err := validateDailyWindow(q.StartAt, q.StopAt, timezone); err != nil {
			return err
		}
	}
	q.RepeatDaily, q.RepeatTimezone = enabled, timezone
	if !enabled {
		q.ResumeAtNext = nil
	}
	m.saveQueuesLocked()
	wakeQueueLocked(q)
	return nil
}

func validateDailyWindow(start, stop *time.Time, timezone string) error {
	if start == nil {
		return errors.New("daily schedule requires a start time")
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil || timezone == "" {
		return errors.New("invalid daily schedule timezone")
	}
	if stop != nil && (!stop.After(*start) || stop.After(start.In(loc).AddDate(0, 0, 1))) {
		return errors.New("daily stop must follow start within one local day")
	}
	return nil
}

// Advance by calendar days in the named timezone, not elapsed 24-hour blocks.
// Keep overnight stop dates attached to their start; skip all missed windows.
func advanceDailyQueue(q *Queue, now time.Time) {
	if q.StartAt == nil {
		q.RepeatDaily = false
		return
	}
	loc, err := time.LoadLocation(q.RepeatTimezone)
	if err != nil {
		q.RepeatDaily = false
		return
	}
	start := q.StartAt.In(loc)
	var stop *time.Time
	if q.StopAt != nil {
		v := q.StopAt.In(loc)
		stop = &v
	}
	for {
		start = start.AddDate(0, 0, 1)
		if stop != nil {
			v := stop.AddDate(0, 0, 1)
			stop = &v
		}
		if start.After(now) {
			break
		}
	}
	q.StartAt, q.StopAt = &start, stop
}

// Only files interrupted by this scheduled stop are eligible next window.
// A file paused manually was removed from inflight or is already non-running.
func (m *Manager) pauseScheduledQueue(q *Queue, inflight map[string]bool) {
	m.mu.Lock()
	if q.RepeatDaily {
		seen := map[string]bool{}
		for _, id := range q.ResumeAtNext {
			seen[id] = true
		}
		for id := range inflight {
			if d := m.byID[id]; d != nil && dstatus(d) == StatusRunning && !seen[id] {
				q.ResumeAtNext = append(q.ResumeAtNext, id)
			}
		}
	}
	m.saveQueuesLocked()
	m.mu.Unlock()
	m.pauseIDs(inflight)
}

func (m *Manager) resumeScheduledQueue(q *Queue) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !q.RepeatDaily {
		return
	}
	var waiting []string
	for _, id := range q.ResumeAtNext {
		if d := m.byID[id]; d != nil {
			d.mu.Lock()
			switch d.Status {
			case StatusPaused:
				d.Status = StatusQueued
			case StatusRunning:
				waiting = append(waiting, id)
			}
			d.mu.Unlock()
		}
	}
	q.ResumeAtNext = waiting
	m.saveQueuesLocked()
}
