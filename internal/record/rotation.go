package record

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func (r *Recorder) Rotate() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.closeCurrent(); err != nil {
		return err
	}
	return r.openRotated()
}

func (r *Recorder) openRotated() error {
	path := filepath.Join(r.dir, fmt.Sprintf("run-%d.log", time.Now().UnixNano()))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	r.open[path] = file
	r.current = file
	r.path = path
	return nil
}
