package app

func init() {
	registerTool(Tool{
		Slug: "ip", Name: "IP/CIDR calculator", Category: "Networking", Icon: "IP",
		Description: "Inspect IPv4/IPv6 ranges, check membership and split subnets.",
		Fields: []Field{
			inputField("input", "IP address or CIDR", "text", "192.0.2.130/24 or 2001:db8::1/64"),
			inputField("candidate", "Address to check (membership)", "text", "192.0.2.42"),
			inputField("prefix", "New prefix length (split)", "number", "26"),
		},
		Actions: []Action{{"inspect", "Inspect"}, {"membership", "Check membership"}, {"split", "Split subnets"}},
	})
}
