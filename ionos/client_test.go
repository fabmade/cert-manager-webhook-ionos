package ionos

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const zonesResponse = `[{"id":"zone-1","name":"example.com","type":"NATIVE"}]`

// newTestClient returns a client that talks to a fake IONOS API served by handler.
func newTestClient(t *testing.T, handler http.HandlerFunc) *IonosClient {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := &IonosClient{httpClient: server.Client()}
	client.SetConfig(context.Background(), &Config{ApiKey: "public.secret", ApiUrl: server.URL})
	return client
}

func serveZones(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(zonesResponse))
}

func TestGetZoneIdByNameIgnoresCase(t *testing.T) {
	client := newTestClient(t, serveZones)

	// DNS names are case-insensitive (RFC 4343); resolvers using 0x20 case
	// randomization may hand cert-manager a mixed-case zone name.
	for _, name := range []string{"example.com", "ExAmPlE.cOm", "EXAMPLE.COM"} {
		zoneId, err := client.GetZoneIdByName(context.Background(), name)
		if err != nil {
			t.Errorf("GetZoneIdByName(%q) returned error: %v", name, err)
			continue
		}
		if zoneId != "zone-1" {
			t.Errorf("GetZoneIdByName(%q) = %q, want %q", name, zoneId, "zone-1")
		}
	}
}

func TestGetZoneIdByNameUnknownZone(t *testing.T) {
	client := newTestClient(t, serveZones)

	if _, err := client.GetZoneIdByName(context.Background(), "other.com"); err == nil {
		t.Fatal("expected an error for a zone that does not exist")
	}
}

func TestApiErrorIncludesResponseBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `[{"code":"UNAUTHORIZED","message":"invalid api key"}]`, http.StatusBadRequest)
	})

	_, err := client.GetZoneIdByName(context.Background(), "example.com")
	if err == nil {
		t.Fatal("expected an error for a 400 response")
	}
	for _, want := range []string{"400 Bad Request", "invalid api key"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestApiErrorTruncatesLongResponseBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, strings.Repeat("x", 10*maxErrorBodyLength), http.StatusBadGateway)
	})

	_, err := client.GetZoneIdByName(context.Background(), "example.com")
	if err == nil {
		t.Fatal("expected an error for a 502 response")
	}
	if len(err.Error()) > 2*maxErrorBodyLength {
		t.Errorf("error message is %d bytes long, response body was not truncated", len(err.Error()))
	}
}
