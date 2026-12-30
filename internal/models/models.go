package models

type Tutorial struct {
	Title string
	URL   string
	Tags  []string
}

var Catalog = []Tutorial{
	{
		Title: "Getting Started with the Claude API in Go",
		URL:   "https://tutorialedge.net/ai/getting-started-with-claude-api-in-go/",
		Tags:  []string{"ai", "go", "anthropic"},
	},
	{
		Title: "Building AI Agents in Go",
		URL:   "https://tutorialedge.net/ai/building-ai-agents-in-go/",
		Tags:  []string{"ai", "go", "agents"},
	},
	// ...more entries
}
