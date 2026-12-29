To install the library, use the following command:

```shell
go get github.com/go-api-libs/toggl/pkg/toggl
```

The client reads your API token, found at the bottom of your [profile page](https://track.toggl.com/profile), from
`TOGGL_TOKEN`. It takes a username and password instead from `TOGGL_API_USERNAME` and `TOGGL_API_PASSWORD`, or either with
`toggl.WithBasic`: a token goes in as the username, with `api_token` as the password. The token gives full access to the
account.

With `toggl.WithDebugFile("toggl.json")`, a response the client cannot decode is decoded as far as possible and added to
that file, its credentials masked, for the specification to learn from.

### Example 1: Return Current User

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	userWithRelated, err := c.GetMe(ctx, &toggl.GetMeParams{WithRelatedData: new(true)})
	if err != nil {
		panic(err)
	}

	fmt.Println(userWithRelated.Fullname)
}
```

### Example 2: Create a time entry

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	timeEntry, err := c.CreateTimeEntry(ctx, 2230580, toggl.NewTimeEntry{
		CreatedWith: "github.com/go-api-libs/toggl",
		Description: "Writing",
		Start:       time.Now(),
		Duration:    toggl.DurationRunning,
		WorkspaceID: 2230580,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(timeEntry.ID)
}
```

### Example 3: Get current time entry

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	timeEntry, err := c.GetCurrentTimeEntry(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println(timeEntry.Description)
}
```

### Example 4: Stop an existing time entry

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	timeEntry, err := c.StopTimeEntry(ctx, 2230580, 3730303299)
	if err != nil {
		panic(err)
	}

	fmt.Println(timeEntry.Duration)
}
```

### Example 5: List time entries

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	timeEntries, err := c.ListTimeEntries(ctx, &toggl.ListTimeEntriesParams{
		StartDate:      time.Now().AddDate(0, 0, -7),
		EndDate:        time.Now(),
		IncludeSharing: new(true),
		Meta:           new(true),
	})
	if err != nil {
		panic(err)
	}

	for _, e := range timeEntries {
		fmt.Println(e.Start, e.Duration, e.Description)
	}
}
```

### Example 6: Create a new organization

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	simpleOrganization, err := c.CreateOrganization(ctx, toggl.NewOrganization{
		Name:          "Your Organization",
		WorkspaceName: "Your Workspace",
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(simpleOrganization.ID)
}
```

### Example 7: List my organizations

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	organizations, err := c.ListOrganizations(ctx)
	if err != nil {
		panic(err)
	}

	for _, o := range organizations {
		fmt.Println(o.ID, o.Name)
	}
}
```

### Example 8: Get organization data

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/toggl/pkg/toggl"
)

func main() {
	c, err := toggl.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	organization, err := c.GetOrganization(ctx, 9011051)
	if err != nil {
		panic(err)
	}

	fmt.Println(organization.Name)
}
```
