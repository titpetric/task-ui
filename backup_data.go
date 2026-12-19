package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	databackup "github.com/titpetric/task-ui/internal/backup"
)

// backupData runs task-ui backup-data, the root's @backup: archive /data, /keys and the compose file.
func backupData(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("backup-data", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	out := flags.String("out", "", "destination directory")
	if err := flags.Parse(args); err != nil {
		return errors.New("usage: task-ui backup-data [-out <dir>]")
	}
	cfg, err := maintenanceConfig()
	if err != nil {
		return err
	}
	dest := *out
	if dest == "" {
		if artifacts := os.Getenv("TASK_UI_ARTIFACTS"); artifacts != "" {
			dest = filepath.Join(artifacts, "backups")
		} else {
			dest = filepath.Join(cfg.DataDir, "backups")
		}
	}
	excludes := []string{}
	if artifacts := os.Getenv("TASK_UI_ARTIFACTS"); artifacts != "" {
		excludes = append(excludes, artifacts)
	}
	excludes = append(excludes, filepath.Join(cfg.DataDir, "artifacts", "tree", "backups"))
	compose := backupComposeFiles(ctx, cfg.DataDir)
	result, err := databackup.Create(ctx, databackup.Options{
		DataDir: cfg.DataDir, KeysDir: cfg.SSHDir, Compose: compose, Exclude: excludes, OutDir: dest,
	})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stdout, "backup: %s (%d files, %d bytes)\n", result.Path, result.Files, result.Bytes); err != nil {
		return err
	}
	for _, name := range result.Compose {
		if _, err := fmt.Fprintf(stdout, "compose: %s\n", name); err != nil {
			return err
		}
	}
	if len(result.Compose) == 0 {
		_, err = fmt.Fprintln(stdout, "compose: none found; put compose.yml in TASK_UI_DATA or set TASK_UI_COMPOSE_FILE")
	}
	return err
}

// backupComposeFiles returns task-ui's compose files, never every compose file in the data tree.
func backupComposeFiles(ctx context.Context, dataDir string) []string {
	var explicit []string
	for _, value := range []string{os.Getenv("TASK_UI_COMPOSE_FILE")} {
		for _, one := range strings.Split(value, ",") {
			if one = strings.TrimSpace(one); one != "" {
				explicit = append(explicit, one)
			}
		}
	}
	if files := regularFiles(explicit); len(files) > 0 {
		return files
	}
	labels, image := composeLabelFiles(ctx)
	if files := regularFiles(labels); len(files) > 0 {
		return files
	}
	return selectCompose(databackup.DiscoverCompose(dataDir), image)
}

// regularFiles returns existing regular files, canonical and unique in order.
func regularFiles(files []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, file := range files {
		if !filepath.IsAbs(file) {
			if abs, err := filepath.Abs(file); err == nil {
				file = abs
			}
		}
		clean := filepath.Clean(file)
		if seen[clean] {
			continue
		}
		if info, err := os.Stat(clean); err != nil || !info.Mode().IsRegular() {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out
}

// composeLabelFiles reads task-ui's compose config paths and image from its container labels.
func composeLabelFiles(ctx context.Context) ([]string, string) {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return nil, ""
	}
	run, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(run, "docker", "inspect", "--format",
		`{{index .Config.Labels "com.docker.compose.project.config_files"}}|{{index .Config.Labels "com.docker.compose.project.working_dir"}}|{{.Config.Image}}`, host)
	out, err := cmd.Output()
	if err != nil {
		return nil, ""
	}
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 3)
	if len(parts) == 0 || parts[0] == "" || parts[0] == "<no value>" {
		if len(parts) == 3 {
			return nil, strings.TrimSpace(parts[2])
		}
		return nil, ""
	}
	working := ""
	if len(parts) >= 2 {
		working = parts[1]
	}
	image := ""
	if len(parts) == 3 {
		image = strings.TrimSpace(parts[2])
	}
	var files []string
	for _, file := range strings.Split(parts[0], ",") {
		file = strings.TrimSpace(file)
		if file == "" {
			continue
		}
		if !filepath.IsAbs(file) && working != "" {
			file = filepath.Join(working, file)
		}
		files = append(files, file)
	}
	return files, image
}

// selectCompose keeps compose files that name the image task-ui's container runs.
func selectCompose(files []string, image string) []string {
	tokens := imageTokens(image)
	if len(tokens) == 0 {
		return nil
	}
	var out []string
	for _, file := range regularFiles(files) {
		data, err := os.ReadFile(file)
		if err != nil || len(data) > 1<<20 {
			continue
		}
		body := string(data)
		for _, token := range tokens {
			if strings.Contains(body, token) {
				out = append(out, file)
				break
			}
		}
	}
	return out
}

// imageTokens returns the image reference and its untagged and undigested forms.
func imageTokens(image string) []string {
	image = strings.TrimSpace(image)
	if image == "" || image == "<no value>" {
		return nil
	}
	out := []string{image}
	name := image
	if at := strings.Index(name, "@"); at > 0 {
		name = name[:at]
	}
	if colon := strings.LastIndex(name, ":"); colon > strings.LastIndex(name, "/") {
		name = name[:colon]
	}
	if name != "" && name != image {
		out = append(out, name)
	}
	return out
}
