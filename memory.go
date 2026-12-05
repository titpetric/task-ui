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

	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/storage"
)

// memoryUsage is what task-ui memory answers to a call it does not know.
const memoryUsage = "usage: task-ui memory ask [-n 5] <question> | add [--scope workspace|project] [--kind kind] [--evidence text] <question> <answer> | show <id> | related <id> | link <from> <rel> <to>"

// memoryCommand runs task-ui memory: the answers a workspace keeps, added and read from a run.
func memoryCommand(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(memoryUsage)
	}
	switch args[0] {
	case "ask":
		return memoryAsk(ctx, args[1:], stdout)
	case "add":
		return memoryAdd(ctx, args[1:], stdout)
	case "show":
		return memoryShow(ctx, args[1:], stdout)
	case "related":
		return memoryRelated(ctx, args[1:], stdout)
	case "link":
		return memoryLink(ctx, args[1:], stdout)
	}
	return errors.New(memoryUsage)
}

// memoryAdd writes a point and prints its ID.
func memoryAdd(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("memory add", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db := flags.String("db", "", "the memory database")
	kind, evidence := flags.String("kind", "fact", "faq, fact, procedure or decision"), flags.String("evidence", "", "where the answer was checked")
	scope := flags.String("scope", "", "workspace or project")
	workspace, project := flags.String("workspace", "", "the workspace folder"), flags.String("project", "", "the project folder")
	if err := flags.Parse(args); err != nil || flags.NArg() != 2 {
		return errors.New(memoryUsage)
	}
	question, answer := flags.Arg(0), flags.Arg(1)
	if strings.TrimSpace(question) == "" || strings.TrimSpace(answer) == "" {
		return errors.New("memory add: a question and an answer are needed")
	}
	if !validMemoryKind(*kind) {
		return errors.New("memory add: the kind is faq, fact, procedure or decision")
	}
	point := storage.MemoryPoint{Kind: *kind, Question: question, Answer: answer, Evidence: *evidence, Scope: *scope, WorkspaceID: *workspace, ProjectID: *project}
	defWorkspace, defProject := memoryDefaults()
	if point.WorkspaceID == "" {
		point.WorkspaceID = defWorkspace
	}
	if point.ProjectID == "" {
		point.ProjectID = defProject
	}
	if point.Scope == "" {
		point.Scope = "workspace"
		if point.ProjectID != "" {
			point.Scope = "project"
		}
	}
	store, err := storage.OpenMemory(ctx, memoryPath(*db))
	if err != nil {
		return err
	}
	defer store.Close()
	written, err := store.Add(ctx, point)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, written.ID)
	return err
}

// memoryAsk prints up to n points that match the question, a line each.
func memoryAsk(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("memory ask", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db, count := flags.String("db", "", "the memory database"), flags.Int("n", 5, "how many points")
	if err := flags.Parse(args); err != nil {
		return errors.New(memoryUsage)
	}
	query := strings.Join(flags.Args(), " ")
	if strings.TrimSpace(query) == "" {
		return errors.New("memory ask: a question is needed")
	}
	store, err := storage.OpenMemory(ctx, memoryPath(*db))
	if err != nil {
		return err
	}
	defer store.Close()
	found, err := store.Ask(ctx, query, *count)
	if err != nil {
		return err
	}
	return printMemoryPoints(stdout, found)
}

// memoryShow prints one point in full with its links.
func memoryShow(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("memory show", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db := flags.String("db", "", "the memory database")
	if err := flags.Parse(args); err != nil {
		return errors.New(memoryUsage)
	}
	id := flags.Arg(0)
	if id == "" {
		return errors.New("memory show: an ID is needed")
	}
	store, err := storage.OpenMemory(ctx, memoryPath(*db))
	if err != nil {
		return err
	}
	defer store.Close()
	point, links, err := store.Show(ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "question: %s\nanswer: %s\nkind: %s\nscope: %s\n", point.Question, point.Answer, point.Kind, point.Scope)
	if point.WorkspaceID != "" {
		fmt.Fprintf(stdout, "workspace: %s\n", point.WorkspaceID)
	}
	if point.ProjectID != "" {
		fmt.Fprintf(stdout, "project: %s\n", point.ProjectID)
	}
	if point.Evidence != "" {
		fmt.Fprintf(stdout, "evidence: %s\n", point.Evidence)
	}
	fmt.Fprintf(stdout, "created: %s\nupdated: %s\n", point.CreatedAt, point.UpdatedAt)
	if point.SupersededBy != "" {
		fmt.Fprintf(stdout, "superseded by: %s\n", point.SupersededBy)
	}
	for _, link := range links {
		fmt.Fprintf(stdout, "link: %s %s %s\n", link.From, link.Rel, link.To)
	}
	return nil
}

// memoryRelated prints the points one link away from an ID, a line each.
func memoryRelated(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("memory related", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db := flags.String("db", "", "the memory database")
	if err := flags.Parse(args); err != nil {
		return errors.New(memoryUsage)
	}
	id := flags.Arg(0)
	if id == "" {
		return errors.New("memory related: an ID is needed")
	}
	store, err := storage.OpenMemory(ctx, memoryPath(*db))
	if err != nil {
		return err
	}
	defer store.Close()
	found, err := store.Related(ctx, id)
	if err != nil {
		return err
	}
	return printMemoryPoints(stdout, found)
}

// memoryLink writes a relation between two points.
func memoryLink(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("memory link", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db := flags.String("db", "", "the memory database")
	if err := flags.Parse(args); err != nil {
		return errors.New(memoryUsage)
	}
	if flags.NArg() != 3 {
		return errors.New("memory link: a from ID, a relation and a to ID are needed")
	}
	store, err := storage.OpenMemory(ctx, memoryPath(*db))
	if err != nil {
		return err
	}
	defer store.Close()
	return store.Link(ctx, flags.Arg(0), flags.Arg(1), flags.Arg(2))
}

// printMemoryPoints prints a point a line: its ID, kind and question.
func printMemoryPoints(stdout io.Writer, points []storage.MemoryPoint) error {
	for _, point := range points {
		if _, err := fmt.Fprintf(stdout, "%s\t%s\t%s\n", point.ID, point.Kind, point.Question); err != nil {
			return err
		}
	}
	return nil
}

// memoryPath returns the memory database a command reads: db, or memory/memory.db under the run's HOME.
func memoryPath(db string) string {
	if db != "" {
		return db
	}
	home := os.Getenv("TASK_UI_HOME")
	if home == "" {
		home = os.Getenv("HOME")
	}
	return filepath.Join(home, "memory", "memory.db")
}

// memoryDefaults returns the workspace and project a run works in: the workspace folder, and the project's folder.
func memoryDefaults() (string, string) {
	workspace := os.Getenv("TASK_UI_WORKSPACE")
	folderID := os.Getenv("TASK_UI_FOLDER")
	if workspace == "" || !strings.HasPrefix(folderID, workspace+"/") {
		return workspace, ""
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(folderID, workspace+"/"), "/")
	if name == "" || name == folder.Home || name == folder.Src {
		return workspace, ""
	}
	return workspace, workspace + "/" + name
}

// validMemoryKind reports whether kind names a point's kind.
func validMemoryKind(kind string) bool {
	switch kind {
	case "faq", "fact", "procedure", "decision":
		return true
	}
	return false
}
