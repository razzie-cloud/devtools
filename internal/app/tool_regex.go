package app

func init() {
	registerTool(Tool{
		Slug: "regex", Name: "Regex tester", Category: "Text", Icon: ".*",
		Description: "Test JavaScript matches, capture groups and replacement previews.",
		Fields: []Field{
			selectField("mode", "Regex operation", "Match", "Replace"),
			inputField("pattern", "Pattern (without / delimiters)", "text", "(?<user>[a-z]+)@(?<host>[a-z.]+)"),
			{ID: "flags", Label: "Flags", Kind: "text", Placeholder: "gimsuy", Value: "g"},
			inputField("input", "Test text", "textarea", "Enter text to test"),
			inputField("replacement", "Replacement string", "textarea", "$<user> at $<host>"),
		},
		Actions: []Action{{ID: "run", Label: "Run"}},
	})
}
