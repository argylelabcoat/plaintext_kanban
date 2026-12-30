package renderers

import "argylelabcoat/plaintext/kanban/db"

type Renderer interface {
	RenderBoard(board *db.Board) ([]byte, error)
	RenderProject(project *db.Project) ([]byte, error)
	RenderTask(task *db.Task) ([]byte, error)
}
