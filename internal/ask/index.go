package ask

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/titpetric/task-ui/storage"
)

// skipDirs are directories an ask index never walks: dependencies, build output and history.
var skipDirs = map[string]bool{
	".git": true, ".hg": true, ".svn": true, "node_modules": true, "vendor": true,
	".venv": true, "venv": true, "templates_c": true, "data": true, "dist": true,
	"build": true, "target": true, "coverage": true,
}

// codeExts are the files an ask index reads: prose and the two languages whose declarations it knows.
var codeExts = map[string]bool{".md": true, ".markdown": true, ".go": true, ".php": true}

// declaredName reads a Go file's top-level func and type names, at the start of a line.
var declaredName = regexp.MustCompile(`(?m)^(?:func\s+(?:\([^)]*\)\s*)?|type\s+)([A-Za-z_]\w*)`)

// ChunkerVersion is the layout documents are cut into; a document cut by an older one is reindexed.
const ChunkerVersion = 1

// Index reads checkout and writes the ask database at dbPath, reindexing the files that changed.
func Index(ctx context.Context, checkout, dbPath string) (Stats, error) {
	store, err := storage.OpenAsk(ctx, dbPath, Migrations())
	if err != nil {
		return Stats{}, err
	}
	defer store.Close()
	docs, err := store.Docs(ctx)
	if err != nil {
		return Stats{}, err
	}
	paths, err := walk(ctx, checkout)
	if err != nil {
		return Stats{}, err
	}
	declared := declaredNames(checkout, paths)
	seen := map[string]bool{}
	stats := Stats{}
	for _, rel := range paths {
		seen[rel] = true
		src, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(rel)))
		if err != nil || (ext(rel) == ".go" && generated(src)) {
			continue
		}
		stats.Files++
		hash := hashOf(src)
		if doc, ok := docs[rel]; ok && doc.Hash == hash && doc.Chunker == ChunkerVersion {
			continue
		}
		chunks, symbols := parse(rel, src, declared)
		for i := range chunks {
			chunks[i].Vec = Embed(chunks[i].Text)
		}
		ingested := time.Now().UTC().Format(time.RFC3339)
		if err := store.Replace(ctx, rel, hash, ingested, ChunkerVersion, chunks, symbols); err != nil {
			return stats, err
		}
		stats.Changed++
		stats.Chunks += len(chunks)
		stats.Symbols += len(symbols)
	}
	removed, err := prune(ctx, store, docs, seen)
	if err != nil {
		return stats, err
	}
	stats.Removed = removed
	return stats, store.ResolveRefs(ctx)
}

// walk returns the files of checkout an index reads, relative and slash-separated, sorted.
func walk(ctx context.Context, checkout string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(checkout, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != checkout && (skipDirs[name] || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !codeExts[ext(name)] {
			return nil
		}
		rel, err := filepath.Rel(checkout, path)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(paths)
	return paths, err
}

// declaredNames returns the top-level names of the checkout's Go files, which a ref may name.
func declaredNames(checkout string, paths []string) map[string]bool {
	names := map[string]bool{}
	for _, rel := range paths {
		if ext(rel) != ".go" {
			continue
		}
		src, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(rel)))
		if err != nil || generated(src) {
			continue
		}
		for _, match := range declaredName.FindAllSubmatch(src, -1) {
			names[string(match[1])] = true
		}
	}
	return names
}

// generated reports a file a tool wrote, which an index skips.
func generated(src []byte) bool {
	head := src
	if len(head) > 1024 {
		head = head[:1024]
	}
	return strings.Contains(string(head), "Code generated") && strings.Contains(string(head), "DO NOT EDIT")
}

// hashOf returns the hex SHA-256 of src.
func hashOf(src []byte) string {
	sum := sha256.Sum256(src)
	return hex.EncodeToString(sum[:])
}

// prune removes the documents the checkout no longer holds, and answers how many.
func prune(ctx context.Context, store *storage.AskStorage, docs map[string]storage.AskDoc, seen map[string]bool) (int, error) {
	removed := 0
	for path := range docs {
		if seen[path] {
			continue
		}
		if err := store.Remove(ctx, path); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
