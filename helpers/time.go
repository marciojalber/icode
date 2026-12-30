package helpers

import "time"

func Time() string {
	return time.Now().Format("03:04:05") + " "
}
