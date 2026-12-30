package db

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Project struct {
	Name  string
	Color string
	Board map[string][]Task
	Path  string
}

// Board is a multi-project view: columns keyed by canonical status,
// cards from every project mixed together, color-coded by project.
type Board struct {
	Name     string
	Projects []*Project
	Columns  map[string][]Task
}

type StatusType int

const (
	Now StatusType = iota
	Next
	Blocked
	Later
	Parked
	Done
	// Legacy statuses, mapped onto canonical columns on load.
	Backlog
	Active
	Verify
)

var Statuses = map[StatusType]string{
	Now: "now", Next: "next", Blocked: "blocked", Later: "later",
	Parked: "parked", Done: "done",
	Backlog: "backlog", Active: "active", Verify: "verify",
}

// ColumnOrder is the left-to-right board order.
var ColumnOrder = []string{"now", "next", "blocked", "later", "parked", "done"}

var ColumnLabels = map[string]string{
	"now": "Now", "next": "Next", "blocked": "Blocked / Waiting",
	"later": "Later", "parked": "Parked", "done": "Done",
}

// legacyDir maps old status directories onto canonical columns.
var legacyDir = map[string]string{"backlog": "later", "active": "now", "verify": "next"}

var DirPerm os.FileMode = 0775

// DefaultColors are assigned in order when a project has no Color set.
var DefaultColors = []string{"#d97706", "#db2777", "#2563eb", "#7c3aed", "#059669", "#64748b", "#dc2626", "#0891b2"}

func (project *Project) AddTask(filename, title, description, status string) (task *Task, err error) {
	task = &Task{Title: title, Description: description, Status: status,
		FileName: filename, ProjectPath: project.Path,
		ProjectName: project.Name, ProjectColor: project.Color}
	project.Board[status] = append(project.Board[status], *task)
	err = task.Save()
	return
}

func CreateProject(root, name string) (project *Project, err error) {
	project = &Project{Name: name, Path: filepath.Join(root, name), Board: map[string][]Task{}}
	for _, col := range ColumnOrder {
		project.Board[col] = []Task{}
		if err = os.MkdirAll(filepath.Join(project.Path, col), DirPerm); err != nil {
			return
		}
	}
	return
}

func isStatusDir(name string) bool {
	if _, ok := ColumnLabels[name]; ok {
		return true
	}
	_, ok := legacyDir[name]
	return ok
}

// LoadProjectDir loads one project. Missing status directories are fine.
// An optional project.md may set Name and Color in frontmatter.
func LoadProjectDir(projpath string) (project *Project, err error) {
	projpath = filepath.Clean(projpath)
	project = &Project{Name: filepath.Base(projpath), Path: projpath, Board: map[string][]Task{}}
	if meta, merr := readFrontmatter(filepath.Join(projpath, "project.md")); merr == nil {
		if v := meta["Name"]; v != "" {
			project.Name = v
		}
		project.Color = meta["Color"]
	}
	dirs := append([]string{}, ColumnOrder...)
	for legacy := range legacyDir {
		dirs = append(dirs, legacy)
	}
	for _, dir := range dirs {
		tasks, terr := TasksFromDir(filepath.Join(projpath, dir))
		if terr != nil {
			if os.IsNotExist(terr) {
				continue
			}
			return nil, terr
		}
		col := dir
		if mapped, ok := legacyDir[dir]; ok {
			col = mapped
		}
		for i := range tasks {
			tasks[i].Status = col
			// project.md is authoritative for display name/color;
			// a task-level Project slug should not shadow it.
			tasks[i].ProjectName = project.Name
			if project.Color != "" {
				tasks[i].ProjectColor = project.Color
			}
		}
		project.Board[col] = append(project.Board[col], tasks...)
	}
	for col := range project.Board {
		sortTasks(project.Board[col])
	}
	return
}

// LoadBoard loads either a single project directory, or a root whose
// subdirectories are projects, and mixes their cards into shared columns.
func LoadBoard(root string) (board *Board, err error) {
	root = filepath.Clean(root)
	board = &Board{Name: filepath.Base(root), Columns: map[string][]Task{}}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	single := false
	for _, e := range entries {
		if e.IsDir() && isStatusDir(e.Name()) {
			single = true
		}
	}
	var paths []string
	if single {
		paths = []string{root}
	} else {
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				paths = append(paths, filepath.Join(root, e.Name()))
			}
		}
		sort.Strings(paths)
	}
	for i, p := range paths {
		project, perr := LoadProjectDir(p)
		if perr != nil {
			return nil, perr
		}
		if project.Color == "" {
			project.Color = DefaultColors[i%len(DefaultColors)]
			for col := range project.Board {
				for j := range project.Board[col] {
					if project.Board[col][j].ProjectColor == "" {
						project.Board[col][j].ProjectColor = project.Color
					}
				}
			}
		}
		board.Projects = append(board.Projects, project)
		for col, tasks := range project.Board {
			board.Columns[col] = append(board.Columns[col], tasks...)
		}
	}
	for col := range board.Columns {
		sortTasks(board.Columns[col])
	}
	return
}

func sortTasks(tasks []Task) {
	sort.SliceStable(tasks, func(i, j int) bool {
		if tasks[i].Due != tasks[j].Due {
			if tasks[i].Due == "" {
				return false
			}
			if tasks[j].Due == "" {
				return true
			}
			return tasks[i].Due < tasks[j].Due
		}
		if tasks[i].Priority != tasks[j].Priority {
			return tasks[i].Priority < tasks[j].Priority
		}
		return tasks[i].Title < tasks[j].Title
	})
}
