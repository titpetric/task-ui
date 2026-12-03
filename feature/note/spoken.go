package note

// Spoken holds a dictated message: Audio is the clip's artifact path and
// Text its transcription.
//
// A prompt's body also carries where the clip is and the brief the session
// opens on. Text is the sentence a thread shows, Body the sentence the agent
// reads. A typed message leaves both empty.
type Spoken struct {
	Audio string
	Text  string
}

// Said reports whether anything was spoken.
func (s Spoken) Said() bool {
	return s.Audio != "" || s.Text != ""
}
