// Package backup archives task-ui's data, keys and compose file as one .tgz.
package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Options names the directories and files a whole-instance backup archives.
type Options struct {
	DataDir string
	KeysDir string
	Compose []string
	Exclude []string
	OutDir  string
	Now     time.Time
}

// Result names the archive a backup wrote and what went into it.
type Result struct {
	Path    string
	Files   int
	Bytes   int64
	Compose []string
}

// manifest is written into every backup beside its data, keys and compose files.
type manifest struct {
	Format   int      `json:"format"`
	Created  string   `json:"created_at"`
	Data     string   `json:"data"`
	Keys     string   `json:"keys"`
	Compose  []string `json:"compose"`
	Sections []string `json:"sections"`
}

// Create writes one whole-instance backup archive and returns its path.
func Create(ctx context.Context, opts Options) (Result, error) {
	if opts.DataDir == "" || opts.KeysDir == "" {
		return Result{}, errors.New("a backup needs a data directory and a key folder")
	}
	if opts.OutDir == "" {
		opts.OutDir = filepath.Join(opts.DataDir, "backups")
	}
	if err := os.MkdirAll(opts.OutDir, 0o700); err != nil {
		return Result{}, err
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	archive, err := createArchive(opts.OutDir, now)
	if err != nil {
		return Result{}, err
	}
	name := filepath.Base(archive.Name())
	failed := true
	defer func() {
		_ = archive.Close()
		if failed {
			_ = os.Remove(name)
		}
	}()
	excludes := append([]string{}, opts.Exclude...)
	if under(opts.OutDir, opts.DataDir) {
		excludes = append(excludes, opts.OutDir)
	}
	sources := make([]string, 0, len(opts.Compose))
	for _, source := range opts.Compose {
		if info, err := os.Stat(source); err == nil && info.Mode().IsRegular() {
			sources = append(sources, source)
		}
	}
	composes := composeNames(sources)
	result := Result{Path: archive.Name(), Compose: make([]string, 0, len(composes))}
	for _, one := range composes {
		result.Compose = append(result.Compose, path.Join("compose", one))
	}
	zw := gzip.NewWriter(archive)
	tw := tar.NewWriter(zw)
	manifestNames := append([]string{"manifest.json"}, result.Compose...)
	if err := writeManifest(tw, opts, manifestNames, now); err != nil {
		return Result{}, err
	}
	stats := &counts{}
	if err := walkTree(ctx, tw, opts.DataDir, "data", excludes, stats); err != nil {
		return Result{}, err
	}
	if err := walkTree(ctx, tw, opts.KeysDir, "keys", nil, stats); err != nil {
		return Result{}, err
	}
	for i, source := range sources {
		if err := writeCompose(tw, source, composes[i]); err != nil {
			return Result{}, err
		}
	}
	if err := tw.Close(); err != nil {
		return Result{}, err
	}
	if err := zw.Close(); err != nil {
		return Result{}, err
	}
	if err := archive.Close(); err != nil {
		return Result{}, err
	}
	failed = false
	final, err := os.Stat(archive.Name())
	if err != nil {
		return Result{}, err
	}
	result.Files = stats.files
	result.Bytes = final.Size()
	return result, nil
}

// createArchive opens a new archive in dir with a timestamped name and mode 0600.
func createArchive(dir string, now time.Time) (*os.File, error) {
	base := "task-ui-" + now.UTC().Format("20060102-150405")
	for n := 1; n < 1000; n++ {
		name := base + ".tgz"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.tgz", base, n)
		}
		full := filepath.Join(dir, name)
		file, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
	}
	return nil, errors.New("too many backups in the same second")
}

// composeNames returns unique archive names for compose sources, numbered on a collision.
func composeNames(files []string) []string {
	seen := map[string]bool{}
	names := make([]string, 0, len(files))
	for _, file := range files {
		base := filepath.Base(file)
		if base == "." || base == "" || base == string(filepath.Separator) {
			continue
		}
		name := base
		for n := 2; seen[name]; n++ {
			name = fmt.Sprintf("%d-%s", n, base)
		}
		seen[name] = true
		names = append(names, name)
	}
	return names
}

// writeManifest writes the backup's JSON manifest as the first archive entry.
func writeManifest(tw *tar.Writer, opts Options, compose []string, now time.Time) error {
	body, err := json.MarshalIndent(manifest{
		Format: 1, Created: now.UTC().Format(time.RFC3339), Data: opts.DataDir, Keys: opts.KeysDir,
		Compose: compose, Sections: []string{"data", "keys", "compose"},
	}, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if err := tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o600, Size: int64(len(body)), ModTime: now.UTC(), Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err = tw.Write(body)
	return err
}

// counts counts the files and bytes a backup added.
type counts struct {
	files int
	bytes int64
}

// walkTree adds one directory under prefix to the archive.
func walkTree(ctx context.Context, tw *tar.Writer, dir, prefix string, excludes []string, stats *counts) error {
	return filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if excluded(file, excludes) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		name := path.Join(prefix, filepath.ToSlash(rel))
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case info.IsDir():
			if err := tw.WriteHeader(&tar.Header{Name: name + "/", Mode: int64(info.Mode().Perm()), ModTime: info.ModTime(), Typeflag: tar.TypeDir}); err != nil {
				return err
			}
		case info.Mode().IsRegular():
			if err := addFile(tw, file, name, info, stats); err != nil {
				return err
			}
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(file)
			if err != nil {
				return err
			}
			if err := tw.WriteHeader(&tar.Header{Name: name, Mode: int64(info.Mode().Perm()), ModTime: info.ModTime(), Typeflag: tar.TypeSymlink, Linkname: target}); err != nil {
				return err
			}
			stats.files++
		}
		return nil
	})
}

// excluded reports whether a path is one of the excluded paths or inside one.
func excluded(file string, excludes []string) bool {
	if len(excludes) == 0 {
		return false
	}
	clean := filepath.Clean(file)
	for _, one := range excludes {
		if one == "" {
			continue
		}
		one = filepath.Clean(one)
		if clean == one {
			return true
		}
		if rel, err := filepath.Rel(one, clean); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// under reports whether dir is inside root.
func under(dir, root string) bool {
	if dir == "" || root == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(dir))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// addFile writes one regular file to the archive.
func addFile(tw *tar.Writer, file, name string, info fs.FileInfo, stats *counts) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: int64(info.Mode().Perm()), Size: info.Size(), ModTime: info.ModTime(), Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	open, err := os.Open(file)
	if err != nil {
		return err
	}
	defer open.Close()
	if _, err := io.Copy(tw, open); err != nil {
		return err
	}
	stats.files++
	stats.bytes += info.Size()
	return nil
}

// writeCompose adds one compose source under compose/ in the archive.
func writeCompose(tw *tar.Writer, source, name string) error {
	open, err := os.Open(source)
	if err != nil {
		return err
	}
	defer open.Close()
	info, err := open.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	return addFile(tw, source, path.Join("compose", name), info, &counts{})
}
