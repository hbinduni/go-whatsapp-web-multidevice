package whatsapp

import (
	"reflect"
	"testing"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestWebhookMessageFlags(t *testing.T) {
	previous, download := cli, config.WhatsappAutoDownloadMedia
	t.Cleanup(func() { cli, config.WhatsappAutoDownloadMedia = previous, download })
	jid := types.NewJID("123", types.DefaultUserServer)
	cli = &whatsmeow.Client{Store: &store.Device{ID: &jid}}
	config.WhatsappAutoDownloadMedia = false
	payload := func(raw *waE2E.Message) map[string]any {
		t.Helper()
		evt := &events.Message{Info: types.MessageInfo{ID: "test", MessageSource: types.MessageSource{Chat: jid, Sender: jid}}, RawMessage: raw}
		result, err := createMessagePayload(t.Context(), evt.UnwrapRaw())
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	text := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String("original"), ContextInfo: &waE2E.ContextInfo{IsForwarded: proto.Bool(true)}}}
	audio := &waE2E.Message{AudioMessage: &waE2E.AudioMessage{URL: proto.String("https://example.org/sample")}}
	wrap := func(m *waE2E.Message) *waE2E.FutureProofMessage { return &waE2E.FutureProofMessage{Message: m} }
	if payload(text)["forwarded"] != true || payload(audio)["audio"] == nil {
		t.Fatal("missing legacy fields")
	}
	for _, tc := range []struct {
		name              string
		original, wrapped *waE2E.Message
		flags             []string
	}{
		{"audio", audio, &waE2E.Message{AudioStickerMessage: wrap(audio)}, []string{"audio_sticker"}},
		{"spoiler", text, &waE2E.Message{SpoilerMessage: wrap(text)}, []string{"spoiler"}},
		{"mention", text, &waE2E.Message{GroupMentionedMessage: wrap(text)}, []string{"group_mentioned"}},
		{"bot", text, &waE2E.Message{BotForwardedMessage: wrap(text)}, []string{"bot_forwarded"}},
		{"combined", text, &waE2E.Message{SpoilerMessage: wrap(&waE2E.Message{BotForwardedMessage: wrap(text)})}, []string{"spoiler", "bot_forwarded"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, got := payload(tc.original), payload(tc.wrapped)
			for _, flag := range tc.flags {
				if _, ok := want[flag]; ok {
					t.Fatalf("ordinary payload contains %s", flag)
				}
				want[flag] = true
			}
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("expected %#v, got %#v", want, got)
			}
		})
	}
}
