package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/titpetric/task-ui/internal/step"
	"github.com/titpetric/task-ui/runner"
)

// stepUsage is what task-ui step answers to a call it does not know.
const stepUsage = "usage: task-ui step [-run id] [-name step] [-home dir] -- <command> [args...]"

// stepCommand runs a command with its output in the run's log and ends task-ui with the command's exit code.
func stepCommand(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("step", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	run, name := flags.String("run", "", "the run whose log and state the step joins"), flags.String("name", "", "the step's name")
	home := flags.String("home", "", "the context directory, $TASK_UI_HOME unless given")
	if err := flags.Parse(args); err != nil || flags.NArg() == 0 {
		return errors.New(stepUsage)
	}
	runID := *run
	if runID == "" {
		runID = os.Getenv("TASK_UI_RUN_ID")
	}
	if runID == "" {
		runID = "session"
	}
	report, err := step.Run(ctx, stepHome(*home), runID, *name, flags.Args())
	if report.Command == "" {
		return err
	}
	if report.Exit == 0 {
		_, err = fmt.Fprintf(stdout, "ok: %s (exit 0)\nlog: %s\n", report.Command, report.Log)
		return err
	}
	fmt.Fprintf(stdout, "failed: %s (exit %d)\nlog: %s\n\n%s\n", report.Command, report.Exit, report.Log, report.Tail)
	return err
}

// stepHome returns the directory where a step writes: the argument, the nearest project's context, then $TASK_UI_HOME, then $HOME.
func stepHome(home string) string {
	if home != "" {
		return home
	}
	if wd, err := os.Getwd(); err == nil {
		if project := runner.ProjectHome(wd); project != "" {
			return project
		}
	}
	if value := os.Getenv("TASK_UI_HOME"); value != "" {
		return value
	}
	if value := os.Getenv("HOME"); value != "" {
		return value
	}
	return "."
}
