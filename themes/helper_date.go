package themes

import (
	"time"
)

func helperDate(format string) string {
	return time.Now().Format(format)
}

