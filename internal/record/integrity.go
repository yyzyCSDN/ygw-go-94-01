package record

import (
	"github.com/cespare/xxhash/v2"
)

func EntryHash(entry Entry) uint64 {
	h := xxhash.New()
	_, _ = h.WriteString(entry.SourceID)
	_, _ = h.WriteString(entry.Message)
	return h.Sum64()
}

func FoldHash(prev uint64, next uint64) uint64 {
	h := xxhash.New()
	_, _ = h.WriteString(itoa(prev))
	_, _ = h.WriteString(itoa(next))
	return h.Sum64()
}

func itoa(value uint64) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 20)
	for value > 0 {
		digits = append(digits, byte('0'+value%10))
		value /= 10
	}
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return string(digits)
}

func (r *Recorder) VerifyChecksum() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	var sum uint64
	for _, entry := range r.recent {
		sum = FoldHash(sum, EntryHash(entry))
	}
	return sum == r.sum
}
