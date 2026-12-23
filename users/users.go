package users

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

const endpoint = "/users"

// List returns users visible to the authenticated account.
func List(ctx context.Context, c *freeagent.Client) ([]User, error) {
	return freeagent.Paginate[User](ctx, c, "/users", "users")
}

// FetchNames lists users and maps each user URL to the user’s first and last name.
func FetchNames(ctx context.Context, c *freeagent.Client) (map[string]string, error) {
	users, err := List(ctx, c)
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(users))
	for _, u := range users {
		m[u.URL] = u.FirstName + " " + u.LastName
	}
	return m, nil
}

// GetCurrent fetches the authenticated user's resource URL and name.
func GetCurrent(ctx context.Context, c *freeagent.Client) (User, error) {
	endpoint := "/users/me"
	result, err := response.Get[User](ctx, c, endpoint, "user")
	if err != nil {
		return User{}, fmt.Errorf("fetch user: %w", err)
	}
	return result, nil
}

// CurrentID fetches the authenticated user's internal numeric ID.
// If you already have a user, use [User.ID] to avoid another request.
func CurrentID(ctx context.Context, c *freeagent.Client) (string, error) {
	user, err := GetCurrent(ctx, c)
	if err != nil {
		return "", err
	}
	return user.ID()
}

// Delete removes an user by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, userID string) error {
	return resource.Delete(ctx, c, "user", endpoint, userID)
}
