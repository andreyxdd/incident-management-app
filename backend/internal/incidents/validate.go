package incidents

import (
	"strings"
	"unicode/utf8"

	"live-coding/internal/contract"
)

func ValidateCreate(req contract.CreateIncidentRequest) map[string]string {
	fields := map[string]string{}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		fields["title"] = "required"
	} else if utf8.RuneCountInString(req.Title) > 255 {
		fields["title"] = "must be at most 255 characters"
	}

	if strings.TrimSpace(req.Description) == "" {
		fields["description"] = "required"
	}

	switch req.Severity {
	case contract.Critical, contract.High, contract.Medium, contract.Low:
	default:
		if req.Severity == "" {
			fields["severity"] = "required"
		} else {
			fields["severity"] = "must be one of: critical, high, medium, low"
		}
	}

	return fields
}
