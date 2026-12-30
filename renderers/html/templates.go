package html

import "html/template"

const taskTemplateText = `<article class="card" style="--c:{{ .ProjectColor }}">
{{ if .ProjectName }}<div class="proj">{{ .ProjectName }}</div>{{ end }}
<h3>{{ .Title }}</h3>
<div class="content">{{ .Description }}</div>
{{ if .Due }}<div class="due">{{ .Due }}</div>{{ end }}
{{ if .AssignedTo }}<div class="assigned">{{ .AssignedTo }}</div>{{ end }}
</article>
`

const boardTemplateText = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{ .Name }}</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;background:#111827;color:#e5e7eb}
header{padding:18px 20px 8px}h1{margin:0 0 10px;font-size:24px}
.chip{display:inline-block;margin:0 6px 6px 0;padding:4px 9px;border:1px solid var(--c);border-left:8px solid var(--c);border-radius:999px;background:#1f2937;font-size:13px}
.board{display:grid;grid-auto-flow:column;grid-auto-columns:minmax(230px,1fr);gap:12px;padding:12px;overflow-x:auto;align-items:start}
.col{background:#1f2937;border-radius:12px;padding:10px;min-height:200px}
.col h2{font-size:15px;margin:2px 2px 10px;text-transform:uppercase;letter-spacing:.06em}
.col small{color:#9ca3af}
.card{background:#f9fafb;color:#111827;border-left:8px solid var(--c);border-radius:8px;padding:10px;margin:0 0 10px;box-shadow:0 1px 4px rgba(0,0,0,.4)}
.proj{color:var(--c);font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:.05em}
.card h3{font-size:15px;margin:4px 0}
.content{font-size:13px;color:#374151}.content p{margin:0}
.due{margin-top:7px;font-size:12px;font-weight:700}
.assigned{margin-top:4px;font-size:12px;color:#6b7280}
@media(max-width:800px){.board{grid-auto-columns:82vw}}
</style>
</head>
<body>
<header><h1>{{ .Name }}</h1>
{{ range .Projects }}<span class="chip" style="--c:{{ .Color }}">{{ .Name }}</span>{{ end }}
</header>
<main class="board">
{{ range .Columns }}<section class="col"><h2>{{ .Title }} <small>{{ len .Tasks }}</small></h2>
{{ range .Tasks }}<article class="card" style="--c:{{ .ProjectColor }}">
{{ if .ProjectName }}<div class="proj">{{ .ProjectName }}</div>{{ end }}
<h3>{{ .Title }}</h3>
<div class="content">{{ .Description }}</div>
{{ if .Due }}<div class="due">{{ .Due }}</div>{{ end }}
{{ if .AssignedTo }}<div class="assigned">{{ .AssignedTo }}</div>{{ end }}
</article>
{{ end }}</section>
{{ end }}</main>
</body>
</html>
`

var taskTemplate = template.Must(template.New("Task").Parse(taskTemplateText))
var boardTemplate = template.Must(template.New("Board").Parse(boardTemplateText))
