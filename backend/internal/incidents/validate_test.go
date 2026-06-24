package incidents_test

import (
	"strings"
	"testing"

	"live-coding/internal/contract"
	"live-coding/internal/incidents"
)

func TestValidateCreate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		fields := incidents.ValidateCreate(contract.CreateIncidentRequest{
			Title: "DB outage", Description: "Primary down", Severity: contract.Critical,
		})
		if len(fields) != 0 {
			t.Fatalf("want no fields got %v", fields)
		}
	})

	t.Run("missing title", func(t *testing.T) {
		fields := incidents.ValidateCreate(contract.CreateIncidentRequest{
			Description: "x", Severity: contract.High,
		})
		if fields["title"] != "required" {
			t.Fatalf("title=%q", fields["title"])
		}
	})

	t.Run("title too long", func(t *testing.T) {
		fields := incidents.ValidateCreate(contract.CreateIncidentRequest{
			Title: strings.Repeat("a", 256), Description: "x", Severity: contract.Low,
		})
		if fields["title"] == "" {
			t.Fatal("expected title error")
		}
	})

	t.Run("missing description", func(t *testing.T) {
		fields := incidents.ValidateCreate(contract.CreateIncidentRequest{
			Title: "t", Severity: contract.Medium,
		})
		if fields["description"] != "required" {
			t.Fatalf("description=%q", fields["description"])
		}
	})

	t.Run("missing severity", func(t *testing.T) {
		fields := incidents.ValidateCreate(contract.CreateIncidentRequest{
			Title: "t", Description: "d",
		})
		if fields["severity"] != "required" {
			t.Fatalf("severity=%q", fields["severity"])
		}
	})

	t.Run("invalid severity", func(t *testing.T) {
		fields := incidents.ValidateCreate(contract.CreateIncidentRequest{
			Title: "t", Description: "d", Severity: contract.Severity("urgent"),
		})
		want := "must be one of: critical, high, medium, low"
		if fields["severity"] != want {
			t.Fatalf("severity=%q want %q", fields["severity"], want)
		}
	})
}
