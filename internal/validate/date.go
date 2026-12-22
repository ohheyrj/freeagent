package validate

import (
	"fmt"
	"time"
)

// Date validates a calendar date in YYYY-MM-DD format.
func Date(field, date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return fmt.Errorf("invalid %s %q: must be a valid YYYY-MM-DD date", field, date)
	}
	return nil
}

// Year validates a four-digit year.
func Year(year int) error {
	if year < 1000 || year > 9999 {
		return fmt.Errorf("invalid year %d: must be a four-digit year", year)
	}
	return nil
}
