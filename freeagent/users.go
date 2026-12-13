package freeagent

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
)

// User identifies a FreeAgent user by resource URL and name.
type User struct {
	URL       string `json:"url"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// ListUsers returns users visible to the authenticated account.
func (c *Client) ListUsers() ([]User, error) {
	return Paginate[User](c, "/users", "users")
}

// FetchUserNames lists users and maps each user URL to the user’s first and last name.
func FetchUserNames(c *Client) (map[string]string, error) {
	users, err := c.ListUsers()
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(users))
	for _, u := range users {
		m[u.URL] = u.FirstName + " " + u.LastName
	}
	return m, nil
}

// GetCurrentUser fetches the authenticated user's resource URL and name.
func (c *Client) GetCurrentUser() (User, error) {
	var result struct {
		User User `json:"user"`
	}
	endpoint := "/users/me"
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return User{}, fmt.Errorf("fetch user: %w", err)
	}
	return result.User, nil
}

func (c *Client) currentUserID() (string, error) {
	user, err := c.GetCurrentUser()
	if err != nil {
		return "", fmt.Errorf("get current user: %w", err)
	}
	u, err := url.Parse(user.URL)
	if err != nil {
		return "", fmt.Errorf("parse current user URL: %w", err)
	}
	userID := path.Base(u.Path)
	if n, err := strconv.ParseUint(userID, 10, 64); err != nil || n == 0 {
		return "", fmt.Errorf("invalid current user ID %q: must be a positive integer", userID)
	}
	return userID, nil
}
