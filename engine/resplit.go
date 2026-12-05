package engine

// Live re-splitting: when a connection finishes its range while others
// still have large ranges left, the idle connection takes over half of the
// largest remaining range instead of going unused, so the last bytes never
// wait on one slow connection. This is the classic download-manager
// behavior: the segment map is fixed at the start, then refined in flight.
//
// Concurrency rules:
//   - d.Segments is preallocated to maxSegs capacity before workers start,
//     so appending a split never moves the backing array and the *Segment
//     pointers handed to workers stay valid for the whole run.
//   - Every read or write of Segment fields during a run holds d.mu.
//   - A split only shrinks a segment's End and appends a new segment for
//     the tail; an in-flight worker notices the shrink at its next chunk
//     boundary, stops cleanly and lets the new segment re-fetch the tail.

// minSplitBytes is the smallest range a re-split may produce for one side.
// Below this the bookkeeping costs more than the parallelism saves.
// Tests may shrink it to exercise splitting with small files.
var minSplitBytes int64 = 1 << 20 // 1 MiB

// maxSegs bounds the total segments one download may grow to, counting the
// initial split plus every re-split. segCount*4 (at least 8, at most 64)
// keeps the map small while leaving ample room to refine.
func maxSegs(segCount int) int {
	n := segCount * 4
	if n < 8 {
		n = 8
	}
	if n > 64 {
		n = 64
	}
	return n
}

// splitLargestLocked halves the segment with the largest remaining range
// and returns the new segment's index. The caller holds d.mu. ok is false
// when nothing is worth splitting (map full, or every remaining range
// smaller than two minSplitBytes halves).
func (d *Download) splitLargestLocked(segCount int) (idx int, ok bool) {
	if len(d.Segments) >= maxSegs(segCount) {
		return 0, false
	}
	best := -1
	var bestRem int64
	for i := range d.Segments {
		s := &d.Segments[i]
		rem := s.End - s.Start - s.Done + 1
		if rem >= 2*minSplitBytes && rem > bestRem {
			best, bestRem = i, rem
		}
	}
	if best < 0 {
		return 0, false
	}
	s := &d.Segments[best]
	cut := s.Start + s.Done + bestRem/2
	oldEnd := s.End
	s.End = cut - 1
	d.Segments = append(d.Segments, Segment{Start: cut, End: oldEnd})
	return len(d.Segments) - 1, true
}
