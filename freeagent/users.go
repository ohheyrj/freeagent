package freeagent

type User struct {
	URL       string `json:"url"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (c *Client) ListUsers() ([]User, error) {
	return Paginate[User](c, "/users", "users")
}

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
