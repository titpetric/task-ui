package note

import (
	"context"
	"os"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	artifactstore "github.com/titpetric/task-ui/feature/artifacts"
	"github.com/titpetric/task-ui/internal/assert"
)

// A dictated message keeps its clip and raw words under the thread, and the note names the clip.
func TestBoard_keepVoice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &artifactstore.Store{Dir: t.TempDir()}
	_, err := store.Write(ctx, "voice/draft-1.wav", []byte("RIFFclip"), "ann")
	assert.NoError(t, err)

	note := &model.Note{ID: "n1", UserName: "ann"}
	board := &Board{Artifacts: store}
	board.keepVoice(ctx, "th1", note, Spoken{Audio: "voice/draft-1.wav", Text: "Deploy the api."})

	assert.Equal(t, "threads/th1/voice/n1.wav", note.AudioPath)
	clip, err := store.Path("threads/th1/voice/n1.wav")
	assert.NoError(t, err)
	data, err := os.ReadFile(clip)
	assert.NoError(t, err)
	assert.Equal(t, "RIFFclip", string(data))
	words, err := store.Path("threads/th1/voice/n1.txt")
	assert.NoError(t, err)
	text, err := os.ReadFile(words)
	assert.NoError(t, err)
	assert.Equal(t, "Deploy the api.", string(text))
	_, err = os.Stat(mustPath(t, store, "voice/draft-1.wav"))
	assert.True(t, os.IsNotExist(err), "the draft clip moves to the thread")
}

// mustPath returns the file of an artifact path, failing the test when the store refuses it.
func mustPath(t *testing.T, store *artifactstore.Store, rel string) string {
	t.Helper()
	path, err := store.Path(rel)
	assert.NoError(t, err)
	return path
}
