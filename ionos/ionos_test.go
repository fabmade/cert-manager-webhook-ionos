package ionos

import (
	"context"
	"testing"
)

func TestSearchZoneNameNormalizesCase(t *testing.T) {
	solver := &ionosSolver{
		context:     context.Background(),
		ionosClient: newTestClient(t, serveZones),
	}

	tests := map[string]string{
		"example.com.":     "example.com",
		"ExAmPlE.cOm.":     "example.com",
		"Sub.EXAMPLE.com.": "example.com",
	}
	for resolvedZone, want := range tests {
		got, err := solver.searchZoneName(resolvedZone)
		if err != nil {
			t.Errorf("searchZoneName(%q) returned error: %v", resolvedZone, err)
			continue
		}
		if got != want {
			t.Errorf("searchZoneName(%q) = %q, want %q", resolvedZone, got, want)
		}
	}
}

func TestChallengeRecordNameNormalizesCase(t *testing.T) {
	got := challengeRecordName("_acme-challenge.ExAmPlE.cOm.")
	if want := "_acme-challenge.example.com"; got != want {
		t.Errorf("challengeRecordName() = %q, want %q", got, want)
	}
}
