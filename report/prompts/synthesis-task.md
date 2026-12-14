Data del report: {{.Date.Italian}} ({{.Date}}).

## Report precedente

{{if .History -}}
Il report precedente è quello del giorno {{.History.Date.Italian}} ({{.History.Date}}). I suoi temi:

{{range .History.Themes}}- id "{{.ID}}": {{.Title}}; normativa: {{.Status.Label}}; punteggio {{.Score}}; scadenza {{.Deadline}}; inizio acquisti {{.BuyingStart}}; ultima data utile per iniziare {{.LastUsefulStart}}; verdetto: {{.Verdict.Label}}
{{end}}
{{- else -}}
Primo report: non c'è un report precedente. Lascia evolution vuoto per tutti i temi.
{{end}}
{{if .Failed -}}
## Ricerche non riuscite

Queste ricerche non hanno dato risultati questa settimana: non hai informazioni nuove su questi argomenti e non devi supplire con quello che sai già.

{{range .Failed}}- {{.}}
{{end}}
{{end -}}
## Notizie della settimana

Una voce per argomento di "Notizie da cercare", con le notizie trovate.

<notizie>
{{.News}}
</notizie>

## Radar normativo

Una voce per normativa da seguire e per ricerca di temi nuovi (discovery vero), con le normative trovate.

<normative>
{{.Radar}}
</normative>
