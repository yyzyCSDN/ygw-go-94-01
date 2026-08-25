package record

type Summary struct {
	Total   int
	Sources map[string]int
}

func (r *Recorder) Summary() Summary {
	r.mu.Lock()
	defer r.mu.Unlock()
	sources := make(map[string]int)
	for _, entry := range r.recent {
		sources[entry.SourceID]++
	}
	return Summary{Total: len(r.recent), Sources: sources}
}

func (r *Recorder) Since(timestamp int64) []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, 0)
	for _, entry := range r.recent {
		if entry.Timestamp >= timestamp {
			out = append(out, entry)
		}
	}
	return out
}

func (r *Recorder) Last() (Entry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.recent) == 0 {
		return Entry{}, false
	}
	return r.recent[len(r.recent)-1], true
}
