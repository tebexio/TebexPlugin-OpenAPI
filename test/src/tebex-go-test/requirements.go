package tebex_go_test

import "testing"

// Requirements is the registry of requirement IDs exercised by this suite. Every
// entry must be covered by at least one test (via covers), and every covers tag
// must name an entry here; TestTraceability enforces both directions.
var Requirements = map[string]string{
	// The spec documents the backend.
	"SPEC_001": "Every operationId in plugin-api.yaml has an SDK operation in the test registry, and every registry entry is in the spec, with the same method and path.",
	"SPEC_002": "Every game-server route in TebexStorePlugin routes/api.php is documented with the same method and path, except the internal Discord-bot routes (/queue/due, /discord/invite-links) the browser redirect /buy/{code} and the deprecated /payment/{transactionId} and /payment/{transactionId}/note aliases; no documented path is missing from the backend.",
	"SPEC_003": "/ping and /versions/{platform} declare `security: []`; every other operation uses the TebexSecret (X-Tebex-Secret header) scheme and documents a 403 response with the Error schema.",
	"SPEC_004": "Every documented success status matches the backend controller (200, 201 or 204 per operation) and is the only 2xx response documented for the operation; operations documented with a 204 or empty 201 have no response body schema.",

	// The gen SDK builds requests the backend reads.
	"REQ_001":  "The gen SDK sends each operation with the backend route's method and concrete path, including the ?paged=1 marker for getPaymentsPaged.",
	"REQ_002":  "The gen SDK sends query parameters with the names the controllers read: from, verbose, limit, paged, page, simple, paginated and package.",
	"REQ_003":  "The gen SDK sends JSON request bodies whose keys are the ones the controllers read (ids; name/price/disabled; package_id/username; ign/price/packages[].id/packages[].options/note; username/status; note; events[] username_id/event_type/event_date/ip; coupon fields; amount/note/expires_at; amount; user/ip/reason), and sendEvents sends a JSON array.",
	"AUTH_001": "The gen SDK sends the configured secret in X-Tebex-Secret on every authenticated operation and sends no secret on /ping and /versions/{platform}.",
	"AUTH_002": "A 403 {error_code, error_message} response on any authenticated operation is returned as an SDK error whose model is the Error schema with error_code 403.",

	// The gen SDK decodes what the backend returns.
	"DECODE_001": "For every operation, the JSON the backend controller builds decodes through the gen SDK without error, and has no undocumented keys and no missing required keys at any depth.",
	"DECODE_002": "Fields the backend returns with more than one JSON type decode in every form: image (URL or false), gui_item (string or integer 54/339), create_giftcard (number or false), PaymentField id (string or integer), options and textValidation (array/object or false), purchaseTotals (object or []), gift card pagination links (object or []).",
	"DECODE_003": "Fields the backend can return as null decode when null: DuePlayer.uuid, CommandPlayer.uuid and meta, OnlineCommandsResponse player.meta, command payment and package, Payment player.uuid and creator_code, PaymentsPage from/to/next_page_url/prev_page_url, GiftCard.expires_at, CheckoutUrl.ident, Package category.id and show_until, CommunityGoal image and last_achieved.",
	"DECODE_004": "Keys the backend leaves out in some cases decode when absent: Package.description (only with verbose), Ban.user (IP bans), GiftCardsResponse.meta (unpaginated), PaymentsPage total/last_page/last_page_url (simple=true), PaymentField value/options/textValidation/rules/usernameValidation.",
	"DECODE_005": "The gen SDK rejects a response that breaks the contract: a missing required key, an undocumented key, or a wrong JSON type each fail decoding.",
	"ERR_001":    "Documented 400, 404 and 422 Error bodies are returned as SDK errors whose Error model has error_code equal to the HTTP status and the backend's error_message.",

	// Live (needs e2e_config.json).
	"LIVE_001": "Against a live store, every operation in the config order returns its documented success status, decodes through the gen SDK, and its raw keys match the SDK model.",
	"LIVE_002": "Against the live API, a missing secret and an unknown secret both return 403 with an Error body.",
	"LIVE_003": "Against the live API, the documented input limits hold: getPayments limit 1 and 100 return 200, 0 and 101 return 400; deleteCommands without ids or with a non-numeric id returns 400; sendEvents with no events, 1001 events, a 65-character username_id or a missing field returns 400; getPackage with an unknown ID returns 400.",
}

// covers tags a test with the requirement IDs it verifies. The tags are read
// statically by TestTraceability, so pass string literals.
func covers(t *testing.T, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if _, ok := Requirements[id]; !ok {
			t.Fatalf("covers: unknown requirement %q", id)
		}
	}
	t.Logf("covers %v", ids)
}
