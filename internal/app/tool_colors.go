package app

func init() {
	registerTool(Tool{
		Slug: "colors", Name: "Color & contrast", Category: "Web", Icon: "◐",
		Description: "Convert sRGB colors and check text contrast with alpha compositing.",
		Fields: []Field{
			inputField("input", "Foreground color", "text", "#202e50 or rgb(32 46 80)"),
			{ID: "background", Label: "Background color", Kind: "text", Placeholder: "#ffcb67", Value: "#ffffff"},
			{ID: "canvas", Label: "Opaque canvas color", Kind: "text", Placeholder: "#ffffff", Value: "#ffffff"},
		},
		Actions: []Action{{ID: "convert", Label: "Convert and check"}},
	})
}
