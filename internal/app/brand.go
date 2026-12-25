// Package app contains the product modules.
package app

import "github.com/imranbru99/manus-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Deskhand", Tagline: "Hand over the task, get back the file",
	Description: "Deskhand is a self-hosted AI agent for finished work. It plans a task, researches, analyses your tables and returns reports and spreadsheets that your team can review, approve and share.",
	Repo:        "https://github.com/imranbru99/manus-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "play", Title: "Tasks that run by themselves", Text: "Describe the result you need. Deskhand plans the work, uses its tools and keeps going until the files are ready."},
		{Icon: "chart", Title: "Table analysis", Text: "Paste a CSV and ask for totals by any column. The numbers are computed by the server, never guessed by a model."},
		{Icon: "file", Title: "Real deliverables", Text: "Reports, CSV files and code are saved with the task. Preview them in the browser or download everything as a ZIP."},
		{Icon: "check", Title: "Review and approve", Text: "Managers approve a result or send it back with a note. The next version starts from the earlier work."},
		{Icon: "book", Title: "Playbooks", Text: "Turn a request you repeat into a form with blanks. Anyone on the team can run it the same way."},
		{Icon: "share", Title: "Replays", Text: "Share a public link that plays the work back step by step, with the files attached. Turn it off at any time."},
	},
	FAQ: []platform.QA{
		{Q: "What can it do without a language model?", A: "The built-in planner reads links, looks topics up, analyses tables, calculates and writes the result to a report. Writing and judgement need a connected model."},
		{Q: "Which models can I connect?", A: "Any OpenAI-compatible endpoint, set for the whole server or for a single workspace."},
		{Q: "Does it control a browser or run code?", A: "No. It reads public pages as text and uses a fixed set of tools. It does not click through websites or execute programs."},
		{Q: "Who can see my tasks?", A: "Members of your workspace. A public replay exists only after someone presses Share."},
		{Q: "Is Deskhand the same as Manus?", A: "No. It is an independent project with its own code and has no connection to the company behind Manus."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Free", Blurb: "For a first few tasks.", Limits: map[string]int64{"runs": 40, "seats": 2, "projects": 2, "datasets": 3, "playbooks": 3}, Perks: []string{"40 tasks a month", "2 projects", "3 tables", "2 seats"}},
		{Key: "crew", Name: "Crew", Blurb: "For a team that delivers every week.", Price: 3900, Limits: map[string]int64{"runs": 1500, "seats": 10, "projects": 50, "datasets": 100, "playbooks": 50}, Perks: []string{"1,500 tasks a month", "50 projects", "100 tables", "10 seats"}},
		{Key: "firm", Name: "Firm", Blurb: "For companies with many clients.", Price: 14900, Limits: map[string]int64{"runs": -1, "seats": -1, "projects": -1, "datasets": -1, "playbooks": -1}, Perks: []string{"Unlimited tasks", "Unlimited projects", "Unlimited tables", "Unlimited seats"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/runs", Label: "Tasks", Icon: "play", Min: "viewer"}, {Href: "/app/reviews", Label: "Review queue", Icon: "check", Min: "viewer"}, {Href: "/app/projects", Label: "Projects", Icon: "folder", Min: "viewer"},
		{Href: "/app/deliverables", Label: "Files", Icon: "file", Min: "viewer"}, {Href: "/app/datasets", Label: "Tables", Icon: "chart", Min: "viewer"}, {Href: "/app/playbooks", Label: "Playbooks", Icon: "book", Min: "viewer"},
	},
	Metrics: map[string]string{"runs": "tasks"},
	Post: platform.Post{Title: "Say what the file should look like", Summary: "A clear order saves the second round.",
		Body: "“Look into this” is the most expensive order there is. The work begins with guessing, and the result starts a discussion about what was wanted.\n\nSay who will read the result, how long it may be and what the reader has to decide with it. Name one thing that must not be missing and one that you do not need. That takes two minutes and usually saves an afternoon.\n\nIn Deskhand you can keep such an order as a playbook. The next person then starts with your experience and not with an empty box."},
	About:     []string{"A chat answer still leaves you with the work of turning it into something you can send. Deskhand is built around the file at the end: the report, the table, the summary for a client.", "Each task shows how the result was reached, so a reviewer can check it before it leaves the team."},
	DocsIntro: "Use the REST API to start tasks, collect their files and manage projects, tables and playbooks.",
}
