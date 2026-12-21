package app

import (
	"context"
	"strings"

	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/phpfront"
)

// frontPlace is the folder or directory a Jobs table runs at.
type frontPlace struct {
	place  *folder.Folder
	skills []*folder.Skill
	shell  *folder.Job
	claude *folder.Job
	agents []*folder.Job
}

// frontGroups groups a place's sources, files, skills and terminals.
func (h *FrontHost) frontGroups(f *folder.Folder, at *frontPlace, files []*folder.Job, dirs []*folder.Folder) []phpfront.Group {
	out := make([]phpfront.Group, 0, len(dirs)+len(files)+1)
	if at != nil {
		out = append(out, h.frontSources(at.place, "")...)
	}
	if len(files) > 0 {
		out = append(out, h.frontGroup(phpfront.Group{Kind: "files", Note: "that run, from the top of " + f.ID + "/"}, f, nil, files))
	}
	if at != nil {
		for _, skill := range at.skills {
			note := skill.Title
			if skill.Dir != "" {
				note = strings.TrimSpace(note + " · in " + skill.Dir + "/")
			}
			out = append(out, h.frontGroup(phpfront.Group{Kind: folder.SkillPrefix + skill.ID, Note: note}, at.place, skill, skill.Jobs))
		}
		var builtins []*folder.Job
		for _, job := range append([]*folder.Job{at.shell, at.claude}, at.agents...) {
			if job != nil {
				builtins = append(builtins, job)
			}
		}
		if builtins != nil {
			out = append(out, h.frontGroup(phpfront.Group{Kind: "built-in", Note: "terminals of your own"}, at.place, nil, builtins))
		}
	}
	for _, dir := range dirs {
		rel := strings.TrimPrefix(dir.Rel, at.rel())
		if dir.ID != f.ID {
			rel = strings.TrimPrefix(dir.ID, f.ID+"/")
		}
		out = append(out, h.frontSources(dir, rel)...)
	}
	return out
}

// agentJobs builds the enabled harness × model resource terminals of a place.
func (h *FrontHost) agentJobs(ctx context.Context, place *folder.Folder) []*folder.Job {
	if h.Agents == nil || h.Agents.Harnesses == nil || h.Agents.Models == nil {
		return nil
	}
	defs, err := h.Agents.Harnesses.ListEnabled(ctx)
	if err != nil {
		return nil
	}
	resources, err := h.Agents.Models.List(ctx)
	if err != nil {
		return nil
	}
	out := make([]*folder.Job, 0, len(defs)*len(resources))
	for _, def := range defs {
		for _, res := range resources {
			label := def.ID + " + " + comboModelLabel(res.Name, res.Model)
			if job := place.AgentCombo(def.ID, res.ID, label); job != nil {
				out = append(out, job)
			}
		}
	}
	return out
}

// comboModelLabel picks the short model name a matrix button shows.
func comboModelLabel(name, model string) string {
	name, model = strings.TrimSpace(name), strings.TrimSpace(model)
	if model != "" && !strings.Contains(model, "/") && len(model) <= 24 {
		return model
	}
	if fields := strings.Fields(name); len(fields) > 1 {
		return fields[len(fields)-1]
	}
	if name != "" {
		return name
	}
	return model
}

// rel is the place's directory inside its folder, with its slash.
func (p *frontPlace) rel() string {
	if p == nil || p.place == nil || p.place.Rel == "" {
		return ""
	}
	return p.place.Rel + "/"
}

// frontSources returns a group per job source of at, its targets in order.
func (h *FrontHost) frontSources(at *folder.Folder, dir string) []phpfront.Group {
	out := make([]phpfront.Group, 0, len(at.Sources))
	for _, source := range at.Sources {
		group := phpfront.Group{Kind: source.Kind, Note: source.File, Source: source.File, Dir: dir, Targets: true}
		if len(source.Command) > 0 {
			group.Note += " · " + strings.Join(source.Command, " ")
		}
		switch {
		case at.Errors != nil:
			group.Empty = "atkins lists no jobs of " + source.File + " until a fix clears its errors."
		case at.Error != "":
			group.Empty = at.Error
		default:
			group.Empty = "No targets in " + source.File + "."
		}
		out = append(out, h.frontGroup(group, at, nil, at.SourceJobs(source)))
	}
	return out
}

// frontGroup is one Jobs row: its folder and each job's front shape.
func (h *FrontHost) frontGroup(group phpfront.Group, at *folder.Folder, skill *folder.Skill, jobs []*folder.Job) phpfront.Group {
	if at != nil {
		group.Folder = phpfront.Where{ID: at.ID, Rel: at.Rel, Allow: at.Allow, Hours: at.Hours}
	}
	group.Jobs = make([]phpfront.Job, 0, len(jobs))
	for _, job := range jobs {
		target := frontFullJob(job)
		target.Confirm = h.frontConfirm(skill, job)
		target.Depends = frontDepends(at, job)
		target.Invokes = frontInvokes(at, job)
		group.Jobs = append(group.Jobs, target)
	}
	return group
}

// frontDepends resolves a job's targets to the jobs of its folder, for the graph.
func frontDepends(at *folder.Folder, job *folder.Job) []phpfront.Depends {
	if at == nil || job == nil || len(job.DependsOn) == 0 {
		return nil
	}
	return resolveDepends(at, job.DependsOn)
}

// frontInvokes resolves the targets a job's steps call, for the graph.
func frontInvokes(at *folder.Folder, job *folder.Job) []phpfront.Depends {
	if at == nil || job == nil || len(job.Invokes) == 0 {
		return nil
	}
	return resolveDepends(at, job.Invokes)
}

// resolveDepends resolves each name to the job of the folder where there is one.
func resolveDepends(at *folder.Folder, names []string) []phpfront.Depends {
	out := make([]phpfront.Depends, 0, len(names))
	for _, text := range names {
		dep := phpfront.Depends{Text: text}
		if first := at.Job(text); first != nil {
			dep.Found, dep.ID, dep.Name, dep.Dir = true, first.ID, first.Name, first.Dir
		}
		out = append(out, dep)
	}
	return out
}

// frontConfirm is the question a compose up or down of task-ui asks, else "".
func (h *FrontHost) frontConfirm(skill *folder.Skill, job *folder.Job) string {
	if h.Compose == "" || skill == nil || job == nil || skill.ID != "compose" || skill.Project != h.Compose {
		return ""
	}
	switch job.Name {
	case "up":
		return "Run compose up for " + skill.Project + "? It recreates the containers of task-ui itself: this page and every run in it go away while it restarts."
	case "down":
		return "Run compose down for " + skill.Project + "? It stops task-ui itself, and nothing here brings it back."
	}
	return ""
}
