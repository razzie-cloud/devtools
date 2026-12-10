package app

func init() {
	registerTool(Tool{
		Slug: "passwords", Name: "Password generator", Category: "Security", Icon: "***",
		Description: "Generate random passwords or EFF wordlist passphrases locally.",
		Fields: []Field{
			selectField("mode", "Generation mode", "Password", "Passphrase"),
			selectField("count", "Count", "1", "5", "10", "20"),
			selectField("words", "Passphrase words", "6", "4", "5", "7", "8", "9", "10", "11", "12"),
			selectField("separator", "Word separator", "Space", "Underscore", "Dot"),
			{ID: "input", Label: "Password length", Kind: "number", Placeholder: "20", Value: "20"},
			inputField("lower", "Lowercase letters (a–z)", "checkbox", ""),
			inputField("upper", "Uppercase letters (A–Z)", "checkbox", ""),
			inputField("digits", "Digits (0–9)", "checkbox", ""),
			inputField("symbols", "ASCII symbols", "checkbox", ""),
		},
		Actions: []Action{{ID: "generate", Label: "Generate"}},
	})
}
