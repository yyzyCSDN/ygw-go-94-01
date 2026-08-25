package record

func (r *Recorder) Truncate(max int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.recent) <= max {
		return 0
	}
	removed := len(r.recent) - max
	r.recent = r.recent[removed:]
	return removed
}

func (r *Recorder) PurgeBefore(timestamp int64) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.recent[:0]
	removed := 0
	for _, entry := range r.recent {
		if entry.Timestamp < timestamp {
			removed++
			continue
		}
		kept = append(kept, entry)
	}
	r.recent = kept
	return removed
}
