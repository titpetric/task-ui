package runner

import (
	"context"
	"errors"
	"os/exec"
)

// Prepare builds a run's command and environment without starting a run.
// The cleanup closes the run's keys and revokes its token.
func (m *Manager) Prepare(ctx context.Context, req Request) (*exec.Cmd, func(), error) {
	if req.Folder == nil || req.Job == nil {
		return nil, nil, errors.New("a run needs a folder and a job")
	}
	session := m.newSession(ctx, req, req.NewRun())
	if !req.NoPull && !session.noWorkspace {
		if err := m.pull(ctx, session); err != nil {
			return nil, nil, err
		}
	}
	keys, err := m.agent(ctx, session)
	if err != nil {
		return nil, nil, err
	}
	closeKeys := func() {
		if keys != nil {
			keys.Close()
		}
	}
	env, revoke, err := m.runToken(session)
	if err != nil {
		closeKeys()
		return nil, nil, err
	}
	session.env = append(session.env, env...)
	proxyEnv, revokeProxy, err := m.tokenEnv(ctx, session.env)
	if err != nil {
		revoke()
		closeKeys()
		return nil, nil, err
	}
	session.env = append(session.env, proxyEnv...)
	cmd, err := m.command(ctx, session)
	if err != nil {
		revokeProxy()
		revoke()
		closeKeys()
		return nil, nil, err
	}
	socket := ""
	if keys != nil {
		socket = keys.Socket
	}
	cmd.Env = append(cmd.Env, "SSH_AUTH_SOCK="+socket)
	return cmd, func() { revokeProxy(); revoke(); closeKeys() }, nil
}
