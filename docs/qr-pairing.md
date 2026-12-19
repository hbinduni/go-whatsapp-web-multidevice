# QR pairing lifecycle

## Phone pairing and code refresh

1. Start pairing with `GET /app/login-with-code?phone=<international-number>`. Display `results.pair_code` and keep `results.pair_session_id` in memory. A new login replaces the active pairing session.
2. On the same gateway, poll `GET /app/login-with-code/status` every two seconds with the session ID in the `X-Pair-Session` header. Keep the usual API authentication. If you override `CORS_ALLOW_HEADERS`, include this header for cross-origin requests.
3. Use the current `results.status` to update the display. Keep codes and session IDs out of logs, URLs and shared events. Both responses use `Cache-Control: no-store`.

| Status | Client behavior |
|---|---|
| `ready` | Show the returned `pair_code`. Replace any previous code. |
| `refreshing` | Hide the old code and keep polling. The gateway requests a replacement without another phone notification. |
| `manual_refresh` | Stop polling. Wait for the user to select **Get new code** to start a new session. |
| `paired` | Clear the code and stop polling. |
| `expired` or `failed` | Clear the code and let the user start again. |

Stop polling on HTTP 404, when the dialog closes, or when the device connects.
The gateway limits the linking window to 160 seconds. Switching to QR, logging out,
stopping the client or explicitly reconnecting cancels pending phone refreshes.
Older gateways that return only `pair_code` still support the initial display.

## QR login

QR login now has one owner per gateway. Repeated `GET /app/login` requests read the active QR instead of disconnecting and starting another login. The response includes `qr_session_id`, `qr_duration` (remaining whole seconds), and `qr_expires_at` (Unix milliseconds). Clients may poll only when the session ID is present; older releases restart pairing on every login request.

The previous implementation sent every rotated QR image to an unbuffered channel, but the HTTP handler read it only once. The next rotation blocked the reader, so pairing completion and failure events stopped being consumed. Cancelling the library QR context and immediately reconnecting the same client also allowed old cleanup or event handlers to affect the replacement connection. Concurrent login requests were not serialized.

The managed session consumes WhatsApp events until completion, publishes rotated images without waiting for an HTTP consumer, and removes its event handler before cleanup completes. Refreshes share the session. Switching to phone-code pairing, logout, stop and explicit reconnect wait for cleanup. Startup and periodic reconnect only operate on saved sessions under the same lifecycle lock. A successful pairing leaves Whatsmeow's normal reconnect intact.

QR images are removed on rotation and session completion. Consumers should not cache them, should use the relative duration to avoid clock skew, and should stop polling when the dialog closes. Failures are logged without QR payloads or pairing codes. Passkey challenges still require a supported user authentication flow; this change does not bypass WhatsApp account restrictions.

Regression coverage is in `src/usecase/qr_pairing_test.go`: concurrent refresh, rotation without an HTTP consumer, secret rotation, stop-before-replacement, failed handshake/render/connect, expiry, saved-session protection and concurrent client replacement. Run `go test -race ./...` and `go vet ./...` from `src/`.
