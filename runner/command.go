package runner

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/claudesession"
)

// claudeEnv returns the variables a prompt run's Claude Code reads for its session, none without one.
func (m *Manager) claudeEnv(session *Session) []string {
	run := session.Run
	if run.ClaudeSession == "" {
		return nil
	}
	env := []string{"TASK_UI_CLAUDE_SESSION=" + run.ClaudeSession}
	if m.opts.ClaudeDir != "" {
		env = append(env, "TASK_UI_CLAUDE_CONFIG="+claudesession.Dir(m.opts.ClaudeDir, run.UserName, run.ClaudeSession))
	}
	if session.resume {
		env = append(env, "TASK_UI_CLAUDE_RESUME=1")
	}
	return env
}

// userEnv returns what a run reads of its user's settings: the git identity its commits carry and the system text it appends.
func (m *Manager) userEnv(ctx context.Context, run *model.Run) []string {
	if m.opts.UserSettings == nil || run.UserID == "" {
		return nil
	}
	values, err := m.opts.UserSettings.Values(ctx, run.UserID)
	if err != nil {
		return nil
	}
	var env []string
	if name := strings.TrimSpace(values["git_author_name"]); name != "" {
		env = append(env, "GIT_AUTHOR_NAME="+name, "GIT_COMMITTER_NAME="+name)
	}
	if email := strings.TrimSpace(values["git_author_email"]); email != "" {
		env = append(env, "GIT_AUTHOR_EMAIL="+email, "GIT_COMMITTER_EMAIL="+email)
	}
	if template := strings.TrimSpace(values["system_template"]); template != "" {
		env = append(env, "TASK_UI_SYSTEM_TEMPLATE="+template)
	}
	return env
}

// command builds the process and its environment for a session.
func (m *Manager) command(ctx context.Context, session *Session) (*exec.Cmd, error) {
	f, job, run := session.Folder, session.Job, session.Run
	args := append([]string{"-l", "-c", `exec "$0" "$@"`}, job.Command...)
	switch {
	// A script step's command is shell input: bash reads it whole.
	case job.IsScript():
		args = []string{"-l", "-c", strings.Join(session.args, " ")}
	// A host job's command carries its args already, as the remote
	// command of ssh.
	case len(session.args) > 0 && !job.IsHost():
		args = append(append(args, "--"), session.args...)
	}
	cmd := exec.Command("bash", args...)
	cmd.Dir = f.Dir
	if session.dir != "" {
		cmd.Dir = session.dir
	}
	cmd.Env = m.parentEnv(ctx)
	cmd.Env = append(cmd.Env, HomeEnv(cmd.Env, session.home)...)
	cmd.Env = append(cmd.Env, ContextEnv(session.home, ProjectHome(cmd.Dir))...)
	// Every run gets its folder's secrets, Claude's built-ins too, and
	// the log of each secret records the run.
	if m.opts.Secrets != nil && !session.noWorkspace {
		secrets, err := m.opts.Secrets.Reaching(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		reads := make([]model.SecretRead, 0, len(secrets))
		for _, secret := range secrets {
			cmd.Env = append(cmd.Env, secret.Name+"="+secret.Content)
			reads = append(reads, model.SecretRead{SecretID: secret.ID, Name: secret.Name, RunID: run.ID, Folder: run.Folder, Dir: run.Dir, Job: run.Job, UserName: run.UserName})
		}
		if m.opts.SecretReads != nil {
			if err := m.opts.SecretReads.Record(ctx, reads); err != nil {
				return nil, err
			}
		}
	}
	vars := map[string]string{}
	if m.opts.Integrations != nil {
		integrated, err := m.opts.Integrations.Env(ctx, run.UserName, session.role)
		if err != nil {
			return nil, err
		}
		for key, value := range integrated {
			vars[key] = value
		}
	}
	for key, value := range m.agentEnv(ctx, session.env) {
		vars[key] = value
	}
	for _, key := range model.SortedKeys(vars) {
		cmd.Env = append(cmd.Env, key+"="+vars[key])
	}
	cmd.Env = append(cmd.Env, m.userEnv(ctx, run)...)
	cmd.Env = append(cmd.Env, session.env...)
	if session.transcript != "" {
		cmd.Env = append(cmd.Env, "TASK_UI_TRANSCRIPT="+session.transcript)
	}
	cmd.Env = append(cmd.Env, m.claudeEnv(session)...)
	cmd.Env = append(cmd.Env,
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"COLUMNS="+strconv.Itoa(int(run.TermCols)),
		"LINES="+strconv.Itoa(int(run.TermRows)),
		"TASK_UI=1",
		"TASK_UI_USER="+run.UserName,
		"TASK_UI_ROLE="+session.role,
		"TASK_UI_FOLDER="+f.ID,
		"TASK_UI_JOB="+job.ID,
		"TASK_UI_RUN_ID="+run.ID,
		"TASK_UI_HOST_PWD="+m.hostPath(cmd.Dir),
	)
	if m.opts.HostData != "" {
		cmd.Env = append(cmd.Env, "TASK_UI_HOST_DATA="+m.opts.HostData)
	}
	if session.permissions != "" {
		cmd.Env = append(cmd.Env, "TASK_UI_PERMISSIONS="+session.permissions)
	}
	// Claude in the run reads what the instance found in its PATH.
	if m.opts.Tooling != nil {
		if tooling := m.opts.Tooling(ctx); tooling != "" {
			cmd.Env = append(cmd.Env, "TASK_UI_TOOLING="+tooling)
		}
	}
	if session.workspace != "" {
		cmd.Env = append(cmd.Env,
			"TASK_UI_WORKSPACE="+session.workspaceName,
			"TASK_UI_WORKSPACE_DIR="+session.workspace,
		)
	}
	if dir := m.artifactDir(run); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		cmd.Env = append(cmd.Env, "TASK_UI_ARTIFACTS="+dir)
	}
	return cmd, nil
}
