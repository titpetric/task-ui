package agent

import (
	"os"
	"syscall"
)

// Shell replaces the process with Claude Code, or the configured harness CLI, in the working directory.
// Claude owns the pty and gets the run context in --append-system-prompt and TASK_UI_HOME in --add-dir. It returns errNoToken when no token is set.
func (a *Agent) Shell(args []string) error {
	if a.harness() != "claude" {
		return a.shellHarness(args)
	}
	if !a.signedIn() {
		return errNoToken
	}
	path, err := a.claudePath()
	if err != nil {
		return err
	}
	wrapper, cleanup, err := a.harnessWrapper(path)
	if err != nil {
		return err
	}
	defer cleanup()
	wd, _ := os.Getwd()
	argv := append([]string{"claude"}, a.claudeArgs()...)
	argv = append(argv, "--append-system-prompt", a.context())
	argv = append(argv, a.homeArgs(wd)...)
	argv = append(argv, args...)
	return syscall.Exec(wrapper, argv, a.environ())
}
