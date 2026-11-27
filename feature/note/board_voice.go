package note

import (
	"context"
	"log/slog"
	"os"

	"github.com/titpetric/task-ui/app/model"
)

// keepVoice copies a dictated message's clip and raw transcript into threads/<id>/voice/.
func (b *Board) keepVoice(ctx context.Context, thread string, note *model.Note, heard Spoken) {
	if b.Artifacts == nil || heard.Audio == "" {
		return
	}
	path, err := b.Artifacts.Path(heard.Audio)
	if err != nil {
		return
	}
	clip, err := os.ReadFile(path)
	if err != nil {
		return
	}
	base := "threads/" + thread + "/voice/" + note.ID
	if _, err := b.Artifacts.Write(ctx, base+".wav", clip, note.UserName); err != nil {
		slog.Warn("voice clip not kept", "note", note.ID, "err", err)
		return
	}
	if heard.Text != "" {
		if _, err := b.Artifacts.Write(ctx, base+".txt", []byte(heard.Text), note.UserName); err != nil {
			slog.Warn("voice transcript not kept", "note", note.ID, "err", err)
		}
	}
	note.AudioPath = base + ".wav"
	_, _ = b.Artifacts.Remove(ctx, heard.Audio, note.UserName)
}
