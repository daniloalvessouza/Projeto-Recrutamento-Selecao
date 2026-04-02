package handlers

import (
	"testing"

	"gorm.io/gorm"
)

func TestNormalizeAndAllowedApplicationStatus(t *testing.T) {
	status := normalizeApplicationStatus("  Entrevista  ")
	if status != "entrevista" {
		t.Fatalf("expected entrevista, got %s", status)
	}
	if !isAllowedApplicationStatus("entrevista") {
		t.Fatal("expected entrevista to be allowed")
	}
	if isAllowedApplicationStatus("desconhecido") {
		t.Fatal("expected desconhecido to be denied")
	}
}

func TestBuildFunnelAndPasswordValidation(t *testing.T) {
	rows := []statusCountRow{{Status: "aplicado", Count: 3}, {Status: "oferta", Count: 1}}
	funnel := buildFunnel(rows)
	if len(funnel) != 7 {
		t.Fatalf("expected funnel with 7 statuses, got %d", len(funnel))
	}
	if !isPasswordValid("Abc123") {
		t.Fatal("expected password to be valid")
	}
	if isPasswordValid("abcdef") || isPasswordValid("123456") || isPasswordValid("abc12") {
		t.Fatal("expected invalid password cases")
	}
}

func TestIsNotFoundError(t *testing.T) {
	if !isNotFoundError(gorm.ErrRecordNotFound) {
		t.Fatal("expected gorm.ErrRecordNotFound to be recognized")
	}
	if isNotFoundError(nil) {
		t.Fatal("expected nil to not be recognized as not found")
	}
}

func TestNewPaginationMetaZeroTotal(t *testing.T) {
	meta := newPaginationMeta(1, 10, 0)
	if meta["totalPages"].(int) != 1 {
		t.Fatalf("expected totalPages to default to 1, got %v", meta["totalPages"])
	}

	metaWithTotal := newPaginationMeta(2, 10, 25)
	if metaWithTotal["totalPages"].(int) != 3 {
		t.Fatalf("expected totalPages 3, got %v", metaWithTotal["totalPages"])
	}
}
