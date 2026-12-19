package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/integration/claude"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/phpfront"
	"github.com/titpetric/task-ui/storage"
)

// askSummarizer generates an answer from retrieved sources.
type askSummarizer interface {
	Summarize(ctx context.Context, env map[string]string, system, prompt, document string) (string, error)
}

// askSourceLimit bounds one source document in memory and in the prompt.
const askSourceLimit = 512 << 10

// askCandidates is how many chunks are ranked before grouping them by document.
const askCandidates = 80

// AskIndexed reports whether a workspace has an ask index to answer from.
func (h *FrontHost) AskIndexed(_ context.Context, workspace string) bool {
	return askIndexed(h.Root, workspace)
}

// BuildAskIndex indexes a workspace's agent-data and returns the file and chunk counts.
func (h *FrontHost) BuildAskIndex(ctx context.Context, workspace string) (phpfront.AskStats, error) {
	return buildAsk(ctx, h.Root, workspace)
}

// Ask returns the chunks of a workspace's ask index that match a question, best first.
func (h *FrontHost) Ask(ctx context.Context, workspace, query string, limit int) []phpfront.AskHit {
	if h.Root == "" || workspace == "" || strings.TrimSpace(query) == "" {
		return nil
	}
	path := filepath.Join(folder.AgentDataDir(h.Root, workspace), "index", "ask.db")
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	store, err := storage.OpenAsk(ctx, path, ask.Migrations())
	if err != nil {
		return nil
	}
	defer store.Close()
	rows, err := store.Chunks(ctx)
	if err != nil {
		return nil
	}
	hits := ask.Rank(query, rows, limit)
	out := make([]phpfront.AskHit, 0, len(hits))
	for _, hit := range hits {
		out = append(out, phpfront.AskHit{
			Workspace: hit.Workspace, Project: hit.Project, Prefix: hit.Prefix, Path: hit.Path,
			Line: hit.Line, End: hit.End, Text: hit.Text, IngestedAt: hit.IngestedAt, Score: hit.Score,
		})
	}
	return out
}

// AskAnswer retrieves the full documents behind a question and answers it with Claude.
func (h *FrontHost) AskAnswer(ctx context.Context, workspace, project, query string, limit int) phpfront.AskAnswer {
	query = strings.TrimSpace(query)
	if h.Root == "" || workspace == "" || query == "" {
		return phpfront.AskAnswer{}
	}
	if limit <= 0 {
		limit = 8
	}
	path := askDB(h.Root, workspace)
	if _, err := os.Stat(path); err != nil {
		return phpfront.AskAnswer{}
	}
	store, err := storage.OpenAsk(ctx, path, ask.Migrations())
	if err != nil {
		return phpfront.AskAnswer{Error: err.Error()}
	}
	defer store.Close()
	rows, err := store.Chunks(ctx)
	if err != nil {
		return phpfront.AskAnswer{Error: err.Error()}
	}
	hits := ask.Rank(query, rows, askCandidates)
	sources := askSources(h.Root, workspace, project, hits, limit)
	result := phpfront.AskAnswer{Sources: sources}
	if len(sources) == 0 {
		return result
	}
	result.Answer, result.Error = h.answerAsk(ctx, query, sources)
	return result
}

// askSources groups ranked chunks by document and reads each full source from disk.
func askSources(root, workspace, project string, hits []ask.Hit, limit int) []phpfront.AskSource {
	roots := workspaceRoots(root, workspace)
	seen := map[string]bool{}
	out := make([]phpfront.AskSource, 0, limit)
	for _, hit := range hits {
		if seen[hit.Path] || !askProjected(hit, project) {
			continue
		}
		seen[hit.Path] = true
		out = append(out, phpfront.AskSource{
			Workspace: hit.Workspace, Project: hit.Project, Prefix: hit.Prefix, Path: hit.Path,
			Line: hit.Line, End: hit.End, Text: askDocumentText(hit, roots), IngestedAt: hit.IngestedAt, Score: hit.Score,
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

// askProjected reports whether a hit belongs to the project a question names.
func askProjected(hit ask.Hit, project string) bool {
	want := strings.ToLower(strings.Trim(strings.TrimSpace(project), "/"))
	if want == "" {
		return true
	}
	path := strings.ToLower(hit.Path)
	have := strings.ToLower(hit.Project)
	return have == want || path == want || strings.HasPrefix(path, want+"/") || strings.Contains(path, "/"+want+"/")
}

// askDocumentText reads a matching document whole, falling back to its best chunk.
func askDocumentText(hit ask.Hit, roots []ask.Root) string {
	best := ""
	for _, root := range roots {
		prefix := root.Prefix
		if prefix != "" && !strings.HasPrefix(hit.Path, prefix+"/") {
			continue
		}
		if len(prefix) < len(best) {
			continue
		}
		best = prefix
	}
	if best == "" && len(roots) == 0 {
		return hit.Text
	}
	var root ask.Root
	found := false
	for _, one := range roots {
		if one.Prefix == best {
			root, found = one, true
			break
		}
	}
	if !found {
		return hit.Text
	}
	rel := hit.Path
	if best != "" {
		rel = strings.TrimPrefix(rel, best+"/")
	}
	file, err := os.Open(filepath.Join(root.Dir, filepath.FromSlash(rel)))
	if err != nil {
		return hit.Text
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, askSourceLimit+1))
	if err != nil || len(data) == 0 {
		return hit.Text
	}
	text := string(data)
	if len(data) > askSourceLimit {
		text = text[:askSourceLimit] + "\n... (truncated)"
	}
	return text
}

// answerAsk sends the retrieved documents to Claude and returns its cited answer.
func (h *FrontHost) answerAsk(ctx context.Context, query string, sources []phpfront.AskSource) (string, string) {
	if h.Summarizer == nil {
		return "", "Claude isn't configured: set up Settings, Integrations, Claude Code or OpenRouter."
	}
	var env map[string]string
	if h.Integrations != nil {
		user := access.UserFrom(ctx)
		name, role := "", ""
		if user != nil {
			name, role = user.Name, string(user.EffectiveRole())
		}
		values, err := h.Integrations.Env(ctx, name, role)
		if err != nil {
			return "", err.Error()
		}
		env = values
	}
	user := access.UserFrom(ctx)
	name, role := "", ""
	if user != nil {
		name, role = user.Name, string(user.EffectiveRole())
	}
	system := claude.Context(name, role, "")
	prompt := "Answer the question using only the numbered sources below. Cite every claim with [n] where n is the source number, and cite several sources when the answer combines them. If the sources do not answer it, say so and name what is missing. Use concise markdown.\n\nQuestion: " + query
	answer, err := h.Summarizer.Summarize(ctx, env, system, prompt, askSourceDocument(sources))
	if err != nil {
		return "", err.Error()
	}
	return answer, ""
}

// askSourceDocument formats numbered sources with their complete text.
func askSourceDocument(sources []phpfront.AskSource) string {
	var out strings.Builder
	for i, source := range sources {
		where := source.Workspace
		if source.Project != "" {
			where += "/" + source.Project
		}
		fmt.Fprintf(&out, "[%d] %s %s lines %d-%d\n%s\n\n", i+1, where, source.Path, source.Line, source.End, source.Text)
	}
	return out.String()
}
