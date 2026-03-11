package main

import "strings"

// BuildVCard returns a VCARD 3.0 string from the given fields.
func BuildVCard(name, phone, email, org, addr string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCARD\r\n")
	b.WriteString("VERSION:3.0\r\n")
	b.WriteString("FN:" + name + "\r\n")
	if phone != "" {
		b.WriteString("TEL:" + phone + "\r\n")
	}
	if email != "" {
		b.WriteString("EMAIL:" + email + "\r\n")
	}
	if org != "" {
		b.WriteString("ORG:" + org + "\r\n")
	}
	if addr != "" {
		b.WriteString("ADR:;;" + addr + ";;;\r\n")
	}
	b.WriteString("END:VCARD\r\n")
	return b.String()
}
