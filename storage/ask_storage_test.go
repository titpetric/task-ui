package storage

import (
	"testing"
)

// TestAskStorage names the ask store and its methods for the linter; the database tests are the integration file.
func TestAskStorage(t *testing.T) {
	t.Parallel()
	_ = OpenAsk
	_ = (*AskStorage).Close
	_ = (*AskStorage).Docs
	_ = (*AskStorage).UpsertRoot
	_ = (*AskStorage).PruneRoots
	_ = (*AskStorage).Replace
	_ = (*AskStorage).ResolveRefs
	_ = (*AskStorage).Remove
	_ = (*AskStorage).Chunks
	_ = (*AskStorage).Stats
	_ = AskChunk{}
	_ = AskSymbol{}
	_ = AskChunkRow{}
	_ = AskDoc{}
	_ = AskStats{}
}
