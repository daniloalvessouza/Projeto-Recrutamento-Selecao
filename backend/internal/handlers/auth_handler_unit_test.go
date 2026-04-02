package handlers

import "testing"

func TestSendVerificationEmailSMTPBranches(t *testing.T) {
	handlerNoAuth := AuthHandler{
		smtpHost: "127.0.0.1",
		smtpPort: "1",
		smtpFrom: "noreply@example.com",
	}
	if err := handlerNoAuth.sendVerificationEmail("user@example.com", "123456"); err == nil {
		t.Fatal("expected SMTP error without auth")
	}

	handlerWithAuth := AuthHandler{
		smtpHost: "127.0.0.1",
		smtpPort: "1",
		smtpFrom: "noreply@example.com",
		smtpUser: "user",
		smtpPass: "pass",
	}
	if err := handlerWithAuth.sendVerificationEmail("user@example.com", "123456"); err == nil {
		t.Fatal("expected SMTP error with auth")
	}
}

func TestSendPasswordResetEmailSMTPBranches(t *testing.T) {
	handlerNoAuth := AuthHandler{
		smtpHost:            "127.0.0.1",
		smtpPort:            "1",
		smtpFrom:            "noreply@example.com",
		verificationCodeTTL: 10,
	}
	if err := handlerNoAuth.sendPasswordResetEmail("user@example.com", "123456"); err == nil {
		t.Fatal("expected SMTP error without auth")
	}

	handlerWithAuth := AuthHandler{
		smtpHost:            "127.0.0.1",
		smtpPort:            "1",
		smtpFrom:            "noreply@example.com",
		smtpUser:            "user",
		smtpPass:            "pass",
		verificationCodeTTL: 10,
	}
	if err := handlerWithAuth.sendPasswordResetEmail("user@example.com", "123456"); err == nil {
		t.Fatal("expected SMTP error with auth")
	}
}
