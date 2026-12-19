# GOWA v2.0.25

## Message webhooks

Incoming message webhooks now identify audio stickers, spoilers, group mentions and bot forwards. The optional fields are `audio_sticker`, `spoiler`, `group_mentioned` and `bot_forwarded`. Each appears only when true. Existing content and the independent `forwarded` flag are preserved. Spoiler text and media remain in the payload, so clients should hide them in previews. See the [webhook reference](webhook-payload.md#optional-message-flags-in-v2025).

## Phone pairing

The login dialog follows code changes requested by WhatsApp. Automatic replacements do not send another push notification. When WhatsApp requires manual refresh, the dialog clears the old code and offers **Get new code**.

The initial response still includes `results.pair_code`. To follow rotations, pass the new `results.pair_session_id` as the `X-Pair-Session` header to `GET /app/login-with-code/status` on the same gateway. See the [pairing lifecycle](qr-pairing.md#phone-pairing-and-code-refresh) and [OpenAPI specification](openapi.yaml).

## Group creation

**Create Group** now lets you choose who can share history with new members. **All members** keeps the existing default. **Admins only** sends `admin_share` in the existing `member_share_group_history_mode` field. This setting controls permission to share history. It does not send history automatically.
