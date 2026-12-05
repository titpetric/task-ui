package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// askUsage is what task-ui ask answers to a call it does not know.
const askUsage = "usage: task-ui ask index [-dir <checkout>] [-db <path>] | task-ui ask [-n 5] [-db <path>] <question>"

// askCommand runs task-ui ask: index a checkout's docs and symbols, or answer a question from the index.
func askCommand(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) > 0 && args[0] == "index" {
		return askIndex(ctx, args[1:], stdout)
	}
	return askAnswer(ctx, args, stdout)
}

// askIndex reads a checkout and writes the ask database, printing the counts of the run.
func askIndex(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("ask index", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir, db := flags.String("dir", ".", "the checkout to index"), flags.String("db", "", "the ask database")
	if err := flags.Parse(args); err != nil {
		return errors.New(askUsage)
	}
	stats, err := ask.Index(ctx, *dir, askPath(*db))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "indexed %d files, %d changed, %d removed: %d chunks, %d symbols\n",
		stats.Files, stats.Changed, stats.Removed, stats.Chunks, stats.Symbols)
	return err
}

// askAnswer prints the chunks that support an answer, with the path, line and ingest time of each.
func askAnswer(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("ask", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db, count := flags.String("db", "", "the ask database"), flags.Int("n", 5, "how many chunks")
	if err := flags.Parse(args); err != nil {
		return errors.New(askUsage)
	}
	query := strings.Join(flags.Args(), " ")
	if strings.TrimSpace(query) == "" {
		return errors.New(askUsage)
	}
	store, err := storage.OpenAsk(ctx, askPath(*db))
	if err != nil {
		return err
	}
	defer store.Close()
	rows, err := store.Chunks(ctx)
	if err != nil {
		return err
	}
	hits := ask.Rank(query, rows, *count)
	if len(hits) == 0 {
		_, err = fmt.Fprintf(stdout, "no support for %q: write or extend a doc that answers it\n", query)
		return err
	}
	for _, hit := range hits {
		if _, err := fmt.Fprintf(stdout, "%s:%d (ingested %s)\n%s\n\n", hit.Path, hit.Line, hit.IngestedAt, hit.Text); err != nil {
			return err
		}
	}
	return nil
}

// askPath returns the ask database a command reads: db, else the index of the project holding the working directory, else the workspace home's.
func askPath(db string) string {
	if db != "" {
		return db
	}
	if cwd, err := os.Getwd(); err == nil {
		if home := runner.ProjectHome(cwd); home != "" {
			return filepath.Join(home, "index", "ask.db")
		}
	}
	home := os.Getenv("TASK_UI_HOME")
	if home == "" {
		home = os.Getenv("HOME")
	}
	return filepath.Join(home, "index", "ask.db")
}
