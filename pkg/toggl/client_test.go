package toggl_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/go-api-libs/api/apitest"
	"github.com/go-api-libs/toggl/pkg/toggl"
)

// An entry with tags, a task and those it is shared with, none of which an entry recorded has.
func TestGetCurrentTimeEntry_TagsAndTask(t *testing.T) {
	t.Parallel()

	base := apitest.BodyServer(t, http.StatusOK, "application/json", []byte(`{"id":1,"workspace_id":2,"description":"Write",
		"tags":["Deep Work"],"tag_ids":[13169096],"task_id":7,"tid":7,"task_name":"Draft","client_id":9,
		"shared_with":[{"accepted":true,"user_id":3,"user_name":"John Doe"}]}`))

	c, err := toggl.NewClient(toggl.WithBaseURL(base), toggl.WithBasic("token", "api_token"))
	if err != nil {
		t.Fatal(err)
	}

	e, err := c.GetCurrentTimeEntry(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(e.TagIDs, []int{13169096}) || e.TaskID == nil || *e.TaskID != 7 || e.TaskName != "Draft" || len(e.SharedWith) != 1 {
		t.Errorf("got %+v", e)
	}
}
