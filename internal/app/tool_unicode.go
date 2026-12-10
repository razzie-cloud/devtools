package app

func init() {
	registerTool(Tool{
		Slug: "unicode", Name: "Unicode inspector", Category: "Text", Icon: "U+",
		Description: "Inspect code points, UTF-8 bytes, invisible characters and normalization.",
		Fields: []Field{
			selectField("normalization", "Normalization form", "NFC", "NFD", "NFKC", "NFKD"),
			inputField("input", "Unicode text", "textarea", "Paste text to inspect"),
		},
		Actions: []Action{{ID: "inspect", Label: "Inspect"}, {ID: "normalize", Label: "Normalize"}},
	})
}
