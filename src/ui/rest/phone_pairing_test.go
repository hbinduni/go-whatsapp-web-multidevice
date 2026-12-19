package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	domainApp "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/app"
	"github.com/gofiber/fiber/v2"
)

type phoneService struct {
	domainApp.IAppUsecase
	starts  int
	current domainApp.PhonePairResponse
}

func (s *phoneService) LoginWithCode(context.Context, string) (domainApp.PhonePairResponse, error) {
	s.starts++
	return domainApp.PhonePairResponse{PairSessionID: "private-session", PairCode: "AAAA-BBBB", Status: "ready"}, nil
}
func (s *phoneService) PairCodeStatus(id string) (domainApp.PhonePairResponse, bool) {
	return s.current, id == "private-session"
}

func TestPhonePairingREST(t *testing.T) {
	app := fiber.New()
	svc := &phoneService{current: domainApp.PhonePairResponse{PairCode: "CCCC-DDDD", Status: "ready"}}
	InitRestApp(app, svc)
	get := func(path, token string, expected int) map[string]string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/app/login-with-code"+path, nil)
		req.Header.Set("X-Pair-Session", token)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != expected || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected status or caching: %d", res.StatusCode)
		}
		var body struct {
			Results map[string]string `json:"results"`
		}
		if err = json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return body.Results
	}
	initial := get("?phone=123456789", "", 200)
	if initial["pair_code"] != "AAAA-BBBB" || initial["pair_session_id"] != "private-session" {
		t.Fatal("initial code or session missing")
	}
	for _, token := range []string{"", "other"} {
		if len(get("/status?pair_session_id=private-session", token, 404)) != 0 {
			t.Fatal("revealed a code without the matching header")
		}
	}
	poll := get("/status", initial["pair_session_id"], 200)
	if poll["pair_code"] != "CCCC-DDDD" || poll["pair_session_id"] != "" {
		t.Fatal("wrong refresh response")
	}
	svc.current = domainApp.PhonePairResponse{Status: "manual_refresh"}
	manual := get("/status", initial["pair_session_id"], 200)
	if _, ok := manual["pair_code"]; ok || manual["status"] != "manual_refresh" || svc.starts != 1 {
		t.Fatal("poll retained a code or restarted pairing")
	}
}
