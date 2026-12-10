package app

func init() {
	registerTool(Tool{
		Slug: "chmod", Name: "Unix permissions", Category: "Security", Icon: "rwx",
		Description: "Convert Unix permission bits between octal, symbolic text and checkboxes.",
		Fields: []Field{
			selectField("mode", "Permission input", "Octal", "Symbolic", "Checkboxes"),
			{ID: "input", Label: "Permission bits", Kind: "text", Placeholder: "0755 or rwxr-xr-x", Value: "0644"},
			inputField("owner-read", "Owner read", "checkbox", ""),
			inputField("owner-write", "Owner write", "checkbox", ""),
			inputField("owner-execute", "Owner execute", "checkbox", ""),
			inputField("setuid", "Setuid", "checkbox", ""),
			inputField("group-read", "Group read", "checkbox", ""),
			inputField("group-write", "Group write", "checkbox", ""),
			inputField("group-execute", "Group execute", "checkbox", ""),
			inputField("setgid", "Setgid", "checkbox", ""),
			inputField("other-read", "Others read", "checkbox", ""),
			inputField("other-write", "Others write", "checkbox", ""),
			inputField("other-execute", "Others execute", "checkbox", ""),
			inputField("sticky", "Sticky", "checkbox", ""),
		},
		Actions: []Action{{ID: "convert", Label: "Convert"}},
	})
}
