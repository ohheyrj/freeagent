package validate

import (
	"fmt"
	"strings"
	"testing"
)

func TestID(t *testing.T) {
	for _, id := range []string{"1", "007", "18446744073709551615"} {
		if err := ID("project", id); err != nil {
			t.Errorf("ID(%q): %v", id, err)
		}
	}
	for _, id := range []string{"", "0", "00", "-1", "+1", " 1", "1.5", "abc", "/projects/1", "18446744073709551616"} {
		want := fmt.Sprintf("invalid project ID %q: must be a positive integer", id)
		if err := ID("project", id); err == nil || err.Error() != want {
			t.Errorf("ID(%q) error = %v, want %q", id, err, want)
		}
	}
}

func TestIDFromURL(t *testing.T) {
	for _, raw := range []string{"/tasks/007", "tasks/007/", "https://api.freeagent.com/v2/tasks/007/?view=all#details"} {
		if got, err := IDFromURL("task", raw); err != nil || got != "007" {
			t.Errorf("IDFromURL(%q) = %q, %v; want 007 and no error", raw, got, err)
		}
	}
	for _, raw := range []string{"", "/tasks/", "/tasks/0", "/tasks/abc", "/tasks/%zz"} {
		if got, err := IDFromURL("task", raw); got != "" || err == nil || !strings.Contains(err.Error(), "task") {
			t.Errorf("IDFromURL(%q) = %q, %v; want empty ID and task error", raw, got, err)
		}
	}
}
