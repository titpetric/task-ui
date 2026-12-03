package detector

import (
	"strings"
)

// invocations maps each job of a pipeline to the jobs its steps call.
func invocations(spec *fileSpec) map[string][]string {
	out := map[string][]string{}
	for name, job := range spec.jobs() {
		if strings.TrimSpace(job.Dir) != "" {
			continue
		}
		var calls []string
		for _, step := range job.steps() {
			if task := strings.TrimSpace(step.Task); task != "" {
				calls = appendUnique(calls, task)
				continue
			}
			for _, command := range stepCommands(step) {
				calls = appendUnique(calls, invokeNames(command)...)
			}
		}
		if len(calls) > 0 {
			out[name] = calls
		}
	}
	return out
}

// jobs returns the pipeline's jobs, from either key a pipeline file uses.
func (s *fileSpec) jobs() map[string]jobSpec {
	out := make(map[string]jobSpec, len(s.Jobs)+len(s.Tasks))
	for name, job := range s.Tasks {
		out[name] = job
	}
	for name, job := range s.Jobs {
		out[name] = job
	}
	return out
}

// stepCommands returns the command lines a step runs.
func stepCommands(step stepSpec) []string {
	commands := []string{step.Run, step.Cmd}
	commands = append(commands, step.Cmds...)
	if len(step.Exec) > 0 {
		commands = append(commands, strings.Join(step.Exec, " "))
	}
	return commands
}

// labelInvocations reads calls from step labels, for a file that will not parse.
func labelInvocations(steps []string) []string {
	var calls []string
	for _, label := range steps {
		calls = appendUnique(calls, invokeNames(label)...)
	}
	return calls
}

// invokeNames returns the jobs a shell command calls, as task or atkins names it.
func invokeNames(command string) []string {
	command = strings.TrimSpace(command)
	command = strings.TrimPrefix(command, "run: ")
	command = strings.TrimPrefix(command, "cmd: ")
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return nil
	}
	switch {
	case fields[0] == "task:" && len(fields) > 1:
		if name, ok := jobName(fields[1]); ok {
			return []string{name}
		}
	case fields[0] == "task":
		if name, ok := taskInvoke(fields[1:]); ok {
			return []string{name}
		}
	case fields[0] == "atkins":
		if name, ok := atkinsInvoke(fields[1:]); ok {
			return []string{name}
		}
	}
	return nil
}

// taskInvoke returns the task a task command runs, false for another file or a listing.
func taskInvoke(tokens []string) (string, bool) {
	for _, token := range tokens {
		switch {
		case token == "-t" || token == "--taskfile" || strings.HasPrefix(token, "--taskfile="):
			return "", false
		case token == "-d" || token == "--dir" || strings.HasPrefix(token, "--dir="):
			return "", false
		case token == "-l" || token == "--list" || token == "-a" || token == "--list-all":
			return "", false
		}
		if !strings.HasPrefix(token, "-") {
			return jobName(token)
		}
	}
	return "", false
}

// atkinsInvoke returns the job an atkins command runs, default for a bare one.
func atkinsInvoke(tokens []string) (string, bool) {
	for _, token := range tokens {
		switch {
		case token == "-f" || token == "--file" || strings.HasPrefix(token, "--file="):
			return "", false
		case token == "-l" || token == "--list" || token == "-v" || token == "--version" || token == "-h" || token == "--help":
			return "", false
		}
	}
	for _, token := range tokens {
		if !strings.HasPrefix(token, "-") {
			return jobName(token)
		}
	}
	return "default", true
}

// jobName refuses a token carrying shell syntax, which names no job.
func jobName(token string) (string, bool) {
	if token == "" || strings.ContainsAny(token, "|&;()<>$`{}*?[]") {
		return "", false
	}
	return token, true
}
