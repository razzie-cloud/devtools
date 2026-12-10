package app

func init() {
	registerTool(Tool{
		Slug: "encoding", Name: "Encoding", Category: "Encoding", Icon: "A↔",
		Description: "Encode and decode Base64, URL components, HTML entities and UTF-8 hex.",
		Fields: []Field{
			selectField("mode", "Encoding", "Base64", "Base64URL", "URL component", "HTML entities", "Hex / UTF-8"),
			selectField("operation", "Action", "Encode", "Decode"),
			inputField("input", "Text", "textarea", "Enter UTF-8 text or encoded data"),
		},
		Actions: []Action{{ID: "run", Label: "Run"}},
	})
}
