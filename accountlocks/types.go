package accountlocks

// Lock represents an account lock that prevents changes through a given date.
type Lock struct {
	LockedToDate        string `json:"locked_to_date"`
	UserLock            bool   `json:"user_lock,omitempty"`
	LockedByDescription string `json:"locked_by_description"`
	LockedByURL         string `json:"locked_by_url,omitempty"`
}

// ListResult contains the company's account locks and the permitted date
// range for setting a user account lock. If EarliestLockDate is absent,
// a user account lock cannot be set.
type ListResult struct {
	Locks            []Lock `json:"account_locks"`
	EarliestLockDate string `json:"earliest_lock_date,omitempty"`
	LatestLockDate   string `json:"latest_lock_date,omitempty"`
}
