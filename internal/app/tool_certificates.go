package app

func init() {
	registerTool(Tool{
		Slug: "certificates", Name: "Certificate inspector", Category: "Security", Icon: "PEM",
		Description: "Inspect pasted PEM certificate details, dates, names and fingerprints.",
		Fields:      []Field{inputField("input", "PEM certificates", "textarea", "Paste one or more PEM certificates")},
		Actions:     []Action{{ID: "inspect", Label: "Inspect"}},
	})
}
