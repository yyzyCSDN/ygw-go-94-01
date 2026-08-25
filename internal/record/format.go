package record

import (
	"fmt"
)

func formatEntry(entry Entry) string {
	return fmt.Sprintf("%d %s %s", entry.Timestamp, entry.SourceID, entry.Message)
}
