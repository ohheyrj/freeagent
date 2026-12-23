package users

import "github.com/ohheyrj/go-freeagent/internal/validate"

// User identifies a FreeAgent user by resource URL and name.
type User struct {
	URL       string `json:"url"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// ID extracts the internal numeric ID from the user's URL without an HTTP request.
func (u User) ID() (string, error) {
	return validate.IDFromURL("user", u.URL)
}
