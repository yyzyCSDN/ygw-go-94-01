package record

func (r *Recorder) Filter(sourceID string) []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, 0)
	for _, entry := range r.recent {
		if entry.SourceID == sourceID {
			out = append(out, entry)
		}
	}
	return out
}

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.recent)
}

func (r *Recorder) Export() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.recent))
	for _, entry := range r.recent {
		out = append(out, formatEntry(entry))
	}
	return out
}
