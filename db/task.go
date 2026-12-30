package db

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type Task struct {
	Title        string
	AssignedTo   string
	Description  string
	Status       string
	FileName     string
	ProjectPath  string
	ProjectName  string
	ProjectColor string
	Due          string
	Priority     int
}

var markdown goldmark.Markdown
var FilePerm os.FileMode = 0644

func init() {
	markdown = goldmark.New(goldmark.WithExtensions(meta.Meta))
}

// readFrontmatter returns simple Key: Value frontmatter from a file.
func readFrontmatter(path string) (map[string]string, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseFrontmatter(string(source)), nil
}

func parseFrontmatter(source string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(source, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return out
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			break
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

func bodyAfterFrontmatter(source string) string {
	lines := strings.Split(source, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return source
	}
	for i, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			return strings.TrimLeft(strings.Join(lines[i+2:], "\n"), "\n")
		}
	}
	return source
}

func (task *Task) Save() error {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "Title: %v\n", task.Title)
	fmt.Fprintf(&b, "AssignedTo: %v\n", task.AssignedTo)
	if task.Due != "" {
		fmt.Fprintf(&b, "Due: %v\n", task.Due)
	}
	if task.Priority != 0 {
		fmt.Fprintf(&b, "Priority: %v\n", task.Priority)
	}
	b.WriteString("---\n\n")
	b.WriteString(task.Description)
	if err := os.MkdirAll(filepath.Dir(task.GetPath()), DirPerm); err != nil {
		return err
	}
	return os.WriteFile(task.GetPath(), []byte(b.String()), FilePerm)
}

func (task *Task) ChangeStatus(newstatus string) error {
	oldpath := task.GetPath()
	task.Status = newstatus
	if err := os.MkdirAll(filepath.Dir(task.GetPath()), DirPerm); err != nil {
		return err
	}
	return os.Rename(oldpath, task.GetPath())
}

func (task *Task) GetPath() string {
	return filepath.Join(task.ProjectPath, task.Status, task.FileName)
}

func metaString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok && v != nil {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func LoadTaskFromFile(path string) (task *Task, err error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	context := parser.NewContext()
	markdown.Parser().Parse(text.NewReader(source), parser.WithContext(context))
	metaData := meta.Get(context)
	// goldmark-meta is YAML; fall back to the simple parser so values
	// like "#d97706" or dates survive exactly as written.
	simple := parseFrontmatter(string(source))
	get := func(key string) string {
		if v := simple[key]; v != "" {
			return v
		}
		return metaString(metaData, key)
	}
	title := get("Title")
	if title == "" {
		return nil, NewErrorTaskMissingMeta(path, "Title")
	}
	priority, _ := strconv.Atoi(get("Priority"))
	statusDir := filepath.Base(filepath.Dir(path))
	task = &Task{
		Title:        title,
		AssignedTo:   get("AssignedTo"),
		Description:  bodyAfterFrontmatter(string(source)),
		FileName:     filepath.Base(path),
		Status:       statusDir,
		ProjectPath:  filepath.Dir(filepath.Dir(path)),
		ProjectName:  get("Project"),
		ProjectColor: get("Color"),
		Due:          get("Due"),
		Priority:     priority,
	}
	return task, nil
}

func TasksFromDir(dirpath string) (tasks []Task, err error) {
	tasks = []Task{}
	entries, err := os.ReadDir(dirpath)
	if err != nil {
		return tasks, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		info, ierr := entry.Info()
		if ierr != nil {
			return tasks, ierr
		}
		if info.Size() == 0 {
			continue
		}
		task, terr := LoadTaskFromFile(filepath.Join(dirpath, entry.Name()))
		if terr != nil {
			return tasks, terr
		}
		tasks = append(tasks, *task)
	}
	return tasks, nil
}
