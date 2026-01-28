package entity

import (
	"fmt"
	"strings"
)

func FormatDate(date string) string {
	date = strings.TrimSpace(date)
	switch len(date) {
	case 8: // YYYYMMDD
		return fmt.Sprintf("%s-%s-%s", date[0:4], date[4:6], date[6:8])
	case 6: // YYYYMM
		return fmt.Sprintf("%s-%s", date[0:4], date[4:6])
	case 4: // YYYY
		return date
	default:
		return date
	}
}
