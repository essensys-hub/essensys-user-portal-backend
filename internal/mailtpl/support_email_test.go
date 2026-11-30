package mailtpl

import "testing"

func TestSupportEmailDefault(t *testing.T) {
	t.Setenv("SUPPORT_EMAIL", "")
	t.Setenv("SMTP_FROM", "noreply@essensys.fr")
	if got := SupportEmail(); got != "support@essensys.fr" {
		t.Fatalf("SupportEmail() = %q, want support@essensys.fr", got)
	}
}

func TestSupportEmailOverride(t *testing.T) {
	t.Setenv("SUPPORT_EMAIL", " aide@essensys.fr ")
	if got := SupportEmail(); got != "aide@essensys.fr" {
		t.Fatalf("SupportEmail() = %q, want aide@essensys.fr", got)
	}
}
