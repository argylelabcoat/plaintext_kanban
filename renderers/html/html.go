package html

import (
	"bytes"
	"html/template"

	"argylelabcoat/plaintext/kanban/db"
	"github.com/yuin/goldmark"
)

type HtmlRenderer struct{}

type renderableTask struct {
	Title        string
	AssignedTo   string
	Description  template.HTML
	ProjectName  string
	ProjectColor template.CSS
	Due          string
}

type renderableColumn struct {
	Title string
	Tasks []renderableTask
}

type renderableProject struct {
	Name  string
	Color template.CSS
}

type renderableBoard struct {
	Name     string
	Projects []renderableProject
	Columns  []renderableColumn
}

func toRenderable(task *db.Task) (renderableTask, error) {
	var desc bytes.Buffer
	if err := goldmark.Convert([]byte(task.Description), &desc); err != nil {
		return renderableTask{}, err
	}
	color := task.ProjectColor
	if color == "" {
		color = "#64748b"
	}
	return renderableTask{
		Title: task.Title, AssignedTo: task.AssignedTo,
		Description: template.HTML(desc.String()),
		ProjectName: task.ProjectName, ProjectColor: template.CSS(color),
		Due: task.Due,
	}, nil
}

func (hr *HtmlRenderer) RenderTask(task *db.Task) ([]byte, error) {
	rt, err := toRenderable(task)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := taskTemplate.Execute(&buf, rt); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (hr *HtmlRenderer) RenderBoard(board *db.Board) ([]byte, error) {
	rb := renderableBoard{Name: board.Name}
	for _, p := range board.Projects {
		rb.Projects = append(rb.Projects, renderableProject{Name: p.Name, Color: template.CSS(p.Color)})
	}
	for _, col := range db.ColumnOrder {
		tasks := board.Columns[col]
		if col == "done" && len(tasks) == 0 {
			continue
		}
		rc := renderableColumn{Title: db.ColumnLabels[col]}
		for i := range tasks {
			rt, err := toRenderable(&tasks[i])
			if err != nil {
				return nil, err
			}
			rc.Tasks = append(rc.Tasks, rt)
		}
		rb.Columns = append(rb.Columns, rc)
	}
	var buf bytes.Buffer
	if err := boardTemplate.Execute(&buf, rb); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (hr *HtmlRenderer) RenderProject(project *db.Project) ([]byte, error) {
	return hr.RenderBoard(&db.Board{
		Name: project.Name, Projects: []*db.Project{project}, Columns: project.Board,
	})
}
