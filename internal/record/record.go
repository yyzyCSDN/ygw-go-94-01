package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Entry struct {
	Timestamp int64
	SourceID  string
	Message   string
}

type Recorder struct {
	mu      sync.Mutex
	dir     string
	open    map[string]*os.File
	current *os.File
	path    string
	sum     uint64
	recent  []Entry
}

func NewRecorder(dir string) *Recorder {
	return &Recorder{dir: dir, open: make(map[string]*os.File)}
}

func (r *Recorder) OpenHandles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.open)
}

func (r *Recorder) Write(entry Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil {
		if err := r.openCurrent(); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(r.current, formatEntry(entry))
	if err != nil {
		return err
	}
	r.sum = FoldHash(r.sum, EntryHash(entry))
	r.recent = append(r.recent, entry)
	return nil
}

func (r *Recorder) Checksum() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sum
}

func (r *Recorder) Recent() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, len(r.recent))
	copy(out, r.recent)
	return out
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for path, file := range r.open {
		_ = file.Close()
		delete(r.open, path)
	}
	r.current = nil
	r.path = ""
	return nil
}

func (r *Recorder) openCurrent() error {
	path := filepath.Join(r.dir, "run.log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	r.open[path] = file
	r.current = file
	r.path = path
	return nil
}

func (r *Recorder) closeCurrent() error {
	if r.current == nil {
		return nil
	}
	if err := r.flushCurrent(); err != nil {
		return err
	}
	delete(r.open, r.path)
	r.current = nil
	r.path = ""
	return nil
}

func (r *Recorder) flushCurrent() error {
	if err := r.current.Sync(); err != nil {
		return err
	}
	return r.current.Close()
}
