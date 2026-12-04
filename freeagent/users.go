package freeagent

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
