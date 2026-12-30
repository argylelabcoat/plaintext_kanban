# plaintext_kanban

A simple CLI tool for rendering a color-coded "task board" from a
directory structure of markdown files. Cards from every project are
mixed into shared status columns, color-coded by project.

## Usage

```sh
./kanban render [projects root or single project path] [output html path]
```

Example: `./kanban render ./Projects board.html`

## Data Format

Each file is a task. Where the file sits in the hierarchy is its status.
Each project may carry a `project.md` with its display name and color:

```
---
Name: House / Workshop
Color: #d97706
---
```

Task frontmatter:

```
---
Title: Scrub first block wall
AssignedTo: @argylelabcoat
Due: 2026-12-29
Priority: 1
---
```

`Due` and `Priority` are optional; cards sort by due date, then
priority, then title. A task may override `Project`/`Color`, but
normally those come from `project.md`. Projects without a color get
one from a default palette.

Directory structure:

* Projects/
  * house/
    * project.md
    * now/
    * next/
    * blocked/
    * later/
    * parked/
    * done/
  * epyc/
    * project.md
    * now/
    * ...

Legacy status directories still load: `active` maps to `now`,
`verify` to `next`, and `backlog` to `later`. Missing status
directories are fine.

## Building

```sh
go build
go test ./...
```
