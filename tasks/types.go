package tasks

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Task describes a FreeAgent task. ProjectURL identifies its associated project.
type Task struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ProjectURL string `json:"project"`
}

// ID extracts the internal numeric ID from the task's URL without an HTTP request.
func (t Task) ID() (string, error) {
	return validate.IDFromURL("task", t.URL)
}
