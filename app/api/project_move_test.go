package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
)

func TestProjectMoved(t *testing.T) {
	t.Parallel()
	moved := api.ProjectMoved{Project: &model.Project{Folder: "acme/web"}}
	body, err := json.Marshal(moved)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "pins") {
		t.Fatalf("a move still answers pins: %s", body)
	}
}
