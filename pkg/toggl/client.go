package toggl

import (
	"context"
	"os"
	"time"
)

// DurationRunning is the duration to create a running time entry with.
const DurationRunning = -time.Second

const (
	keyToken    = "TOGGL_TOKEN"
	keyUserName = "TOGGL_API_USERNAME"
	keyPassword = "TOGGL_API_PASSWORD"
)

func init() {
	// You can find your API token at the bottom of the [profile page].
	//
	// [profile page]: https://track.toggl.com/profile
	token := os.Getenv(keyToken)
	if token == "" || os.Getenv(keyUserName) != "" || os.Getenv(keyPassword) != "" {
		return
	}

	if err := os.Setenv(keyUserName, token); err != nil {
		panic(err)
	}

	if err := os.Setenv(keyPassword, "api_token"); err != nil {
		panic(err)
	}
}

// ListTimeEntriesInRange lists the time entries that start between start and end, with their metadata and sharing
// details.
func (c *Client) ListTimeEntriesInRange(ctx context.Context, start, end time.Time) (TimeEntries, error) {
	return c.ListTimeEntries(ctx, &ListTimeEntriesParams{
		StartDate:      start,
		EndDate:        end,
		Meta:           new(true),
		IncludeSharing: new(true),
	})
}
