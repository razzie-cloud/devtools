package app

func init() {
	registerTool(Tool{
		Slug: "http", Name: "HTTP reference", Category: "Web", Icon: "HTTP",
		Description: "Find status codes, inspect pasted headers and explain cache directives.",
		Fields: []Field{
			selectField("mode", "HTTP operation", "Headers", "Status codes", "Cache-Control"),
			selectField("context", "Header context", "Response", "Request"),
			inputField("input", "Status search, headers or cache directives", "textarea", "Paste HTTP headers, enter a status search or a Cache-Control value"),
		},
		Actions: []Action{{ID: "run", Label: "Run"}},
	})
}
