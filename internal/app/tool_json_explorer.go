package app

func init() {
	registerTool(Tool{
		Slug: "json-explorer", Name: "JSON explorer", Category: "Data", Icon: "{/}",
		Description: "Look up JSON Pointers and compare document structures without rounding numbers.",
		Fields: []Field{
			selectField("mode", "Explorer mode", "JSON Pointer", "Structural comparison"),
			inputField("input", "JSON document", "textarea", "Paste JSON to inspect"),
			inputField("pointer", "JSON Pointer (empty selects the root)", "text", "/users/0/id"),
			inputField("right", "JSON to compare", "textarea", "Paste the second JSON document"),
		},
		Actions: []Action{{ID: "run", Label: "Run"}},
	})
}
