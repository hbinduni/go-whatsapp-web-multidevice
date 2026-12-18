package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/gofiber/fiber/v2"
	"go.mau.fi/whatsmeow"
)

func TestUnregisteredRecipient(t *testing.T) {
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		return HandleError(c, fmt.Errorf("%w: no LID found for 123@s.whatsapp.net", whatsmeow.ErrRecipientNotOnWhatsApp))
	})
	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	var body utils.ResponseData
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest || body.Code != "INVALID_JID" || body.Message != "user is not registered" {
		t.Fatalf("unexpected response: %d %+v", resp.StatusCode, body)
	}
}
