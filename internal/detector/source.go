package detector

import (
	"github.com/titpetric/task-ui/feature/skills"
)

// Source is a convention found in a folder: its file, command and targets.
type Source struct {
	// Kind names the convention: atkins, task, make, npm, composer, bake, script.
	Kind string `json:"kind"`
	// File is the file holding the targets, relative to the folder.
	File string `json:"file"`
	// Name and Description come from the file's own header, where it has one.
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	// Command is the argv prefix that runs a target, such as
	// `atkins -f atkins.yml` or `npm run`. A target's Args follow the command.
	Command []string `json:"command"`

	// Includes are files the source reads into its variables.
	Includes []string `json:"includes,omitempty"`

	Targets []*Target `json:"targets"`

	// Error holds the parse error when the file does not parse.
	Error string `json:"error,omitempty"`
	// Errors are the findings of atkins' linter for a pipeline it lists
	// no jobs of, each naming its file relative to the folder.
	Errors []skills.Finding `json:"errors,omitempty"`

	// Aside marks a source listed beside the folder's own, whose targets
	// keep their names: the loose scripts of a scripts folder with a pipeline.
	Aside bool `json:"aside,omitempty"`
}

// Target returns the target named name, or nil.
func (s *Source) Target(name string) *Target {
	if s == nil {
		return nil
	}
	for _, target := range s.Targets {
		if target.Name == name {
			return target
		}
	}
	return nil
}
