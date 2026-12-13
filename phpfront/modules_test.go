package phpfront_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/phpfront"
)

// TestFront_Modules is the front end stating its own shape: every directory
// under modules/ registers itself at startup.
//
// The registration runs the PHP, so a modinfo.php that names itself wrongly
// fails here and not on an instance.
func TestFront_Modules(t *testing.T) {
	root, err := phpfront.Extract(t.TempDir())
	assert.NoError(t, err)

	front, err := phpfront.New(phpfront.NewOptions(root))
	assert.NoError(t, err)

	modules, err := front.Modules(context.Background())
	assert.NoError(t, err)

	registered := map[string]*phpfront.Module{}
	for _, module := range modules {
		registered[module.Plugin] = module
	}

	dirs, err := os.ReadDir(filepath.Join(root, phpfront.ModulesDir))
	assert.NoError(t, err)

	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		t.Run(dir.Name(), func(t *testing.T) {
			module, ok := registered[dir.Name()]
			assert.True(t, ok, "the directory registered no module")
			if !ok {
				return
			}
			assert.Equal(t, "taskui/"+dir.Name(), module.Name())
			assert.NotEmpty(t, module.Title)
			assert.NotEmpty(t, module.Icon)
		})
	}
}
