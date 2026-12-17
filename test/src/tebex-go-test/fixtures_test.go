package tebex_go_test

// Backend-shaped response bodies for the contract tests. Each fixture is written
// from the TebexStorePlugin controller or transformer named in its comment
// (upstream/master 8de7f6e), not from plugin-api.yaml, so that decoding them
// through the gen SDK checks the spec against what the backend sends. JSON types
// follow the source: (int)/(bool)/(string) casts, number_format() strings,
// unconverted DB columns (int columns are ints, decimal columns are strings) and
// PHP's json_encode of [] (an empty array, never {}).

// fixture is one response the fake API returns.
type fixture struct {
	name   string
	status int
	body   string
	ct     string // Content-Type; application/json when empty
}

const paymentComplete = `{
	"id": 1001,
	"amount": "10.00",
	"date": "2025-01-27T12:00:00+00:00",
	"gateway": {"id": 1, "name": "PayPal"},
	"status": "Complete",
	"currency": {"iso_4217": "GBP", "symbol": "£"},
	"email": "customer@example.com",
	"player": {"id": 1, "name": "TebexDev", "uuid": "365bfa21803249ee9b634fe890c9d127"},
	"packages": [{"quantity": 1, "id": 6276316, "name": "VIP"}],
	"notes": [{"created_at": "2025-01-27 12:00:00", "note": "Refunded in-game items."}],
	"creator_code": null
}`

// PaymentTransformer: a payment with no username uses id 0, empty name/uuid.
const paymentNoPlayer = `{
	"id": 1002,
	"amount": "4.99",
	"date": "2025-01-27T13:00:00+01:00",
	"gateway": {"id": 3, "name": "Stripe"},
	"status": "Pending Checkout",
	"currency": {"iso_4217": "EUR", "symbol": "€"},
	"email": "",
	"player": {"id": 0, "name": "", "uuid": ""},
	"packages": [],
	"notes": [],
	"creator_code": "CREATOR"
}`

// PaymentTransformer with an offline-mode username whose uuid column is NULL.
const paymentNullUUID = `{
	"id": 1003,
	"amount": "1.00",
	"date": "2025-01-27T12:00:00+00:00",
	"gateway": {"id": 1, "name": "PayPal"},
	"status": "Refund",
	"currency": {"iso_4217": "USD", "symbol": "$"},
	"email": "customer@example.com",
	"player": {"id": 7, "name": "OfflinePlayer", "uuid": null},
	"packages": [{"quantity": 2, "id": 6276317, "name": "Coins"}],
	"notes": [],
	"creator_code": null
}`

// PackageTransformer::transform($package, $verbose).
const packageVerbose = `{
	"id": 6276316,
	"name": "VIP",
	"image": "https://dunb17ur4ymx4.cloudfront.net/packages/images/vip.png",
	"price": 10.5,
	"expiry_length": 30,
	"expiry_period": "day",
	"type": "subscription",
	"category": {"id": 2678688, "name": "Ranks"},
	"global_limit": 0,
	"global_limit_period": "none",
	"user_limit": 1,
	"user_limit_period": "monthly",
	"servers": [{"id": 456, "name": "Lobby"}],
	"required_packages": [6276317],
	"require_any": true,
	"create_giftcard": 5.5,
	"show_until": "2025-12-31 00:00:00",
	"gui_item": "DIAMOND",
	"disabled": false,
	"disable_quantity": false,
	"custom_price": true,
	"choose_server": true,
	"limit_expires": false,
	"inherit_commands": false,
	"variable_giftcard": false,
	"description": "<p>VIP rank</p>"
}`

// PackageTransformer without verbose: no description, no image (false), no gift
// card (false), no category (null id), no servers.
const packagePlain = `{
	"id": 6276317,
	"name": "Coins",
	"image": false,
	"price": 1,
	"expiry_length": 0,
	"expiry_period": "day",
	"type": "single",
	"category": {"id": null, "name": "Uncategorised"},
	"global_limit": 100,
	"global_limit_period": "daily",
	"user_limit": 0,
	"user_limit_period": "none",
	"servers": [],
	"required_packages": [],
	"require_any": false,
	"create_giftcard": false,
	"show_until": null,
	"gui_item": "",
	"disabled": true,
	"disable_quantity": true,
	"custom_price": false,
	"choose_server": false,
	"limit_expires": true,
	"inherit_commands": true,
	"variable_giftcard": true
}`

// CouponTransformer.
const coupon = `{
	"id": 123,
	"code": "SUMMER10",
	"effective": {"type": "package", "packages": [6276316], "categories": []},
	"discount": {"type": "percentage", "percentage": 10.0, "value": 0.0},
	"expire": {"redeem_unlimited": "false", "expire_never": "true", "limit": 1, "date": "1970-01-01T00:00:00+00:00"},
	"basket_type": "both",
	"start_date": "2025-01-01T00:00:00+00:00",
	"user_limit": 0,
	"minimum": 0.0,
	"username": "",
	"note": ""
}`

// GiftCardTransformer.
const giftCard = `{
	"id": 55,
	"code": "0000123456789012",
	"balance": {"starting": "10.00", "remaining": "7.50", "currency": "GBP"},
	"note": "",
	"void": false,
	"created_at": "2025-01-27T12:00:00+00:00",
	"expires_at": null
}`

const giftCardExpiring = `{
	"id": 56,
	"code": "0000123456789013",
	"balance": {"starting": "5.00", "remaining": "0.00", "currency": "GBP"},
	"note": "Prize",
	"void": true,
	"created_at": "2025-01-27T12:00:00+00:00",
	"expires_at": "2025-12-31T23:59:59+00:00"
}`

// BanTransformer: "user" only when the ban has a username.
const banPlayer = `{"id": 1, "time": "2025-01-27T12:00:00+00:00", "ip": "", "reason": "Chargeback", "user": {"ign": "TebexDev", "uuid": "365bfa21803249ee9b634fe890c9d127"}}`
const banIP = `{"id": 2, "time": "2025-01-27T12:00:00+00:00", "ip": "203.0.113.7", "reason": ""}`

// errorBody is the {error_code, error_message} body every controller returns.
func errorBody(code int, msg string) fixture {
	return fixture{name: "error", status: code, body: `{"error_code": ` + itoa(code) + `, "error_message": "` + msg + `"}`}
}

// fixtures maps each operationId to the success bodies the backend can return.
// The first fixture is the base case; the rest cover the alternative JSON types,
// nulls and absent keys (DECODE_002-004).
var fixtures = map[string][]fixture{
	// PingController: response('OK').
	"ping": {{name: "ok", status: 200, body: "OK", ct: "text/plain; charset=UTF-8"}},
	// VersionController::getLatestVersions.
	"getLatestPluginVersion": {{name: "version", status: 200, body: `{"version": "13.0.0", "released": "2024-01-27T12:00:00+0000"}`}},
	// InformationController::getInformation.
	"getWebstoreInfo": {{name: "info", status: 200, body: `{
		"account": {"id": 123, "domain": "https://example.tebex.io", "name": "Example", "currency": {"iso_4217": "GBP", "symbol": "£"},
			"online_mode": true, "game_type": "Minecraft (Offline/Geyser)", "log_events": true, "public_token": "t66x-7cd928b1e9399909e6810edac6dc1fd1eefc57cb"},
		"server": {"id": 456, "name": "Lobby"},
		"analytics": {"internal": {"project": "", "key": ""}}}`}},
	// InformationController::postServerInformation: $this->response->noContent().
	"setServerInformation": {{name: "no content", status: 204}},
	// AnalyticController::postStartup: $this->response->created().
	"sendStartupAnalytics": {{name: "created", status: 201, body: ""}},

	// QueueController::getQueue: plugin_username_id AS id (int), username AS name,
	// username id AS uuid, or NULL AS uuid for offline-mode Minecraft.
	"getDuePlayers": {
		{name: "players", status: 200, body: `{"meta": {"execute_offline": true, "next_check": 120, "more": false},
			"players": [{"id": 1, "name": "TebexDev", "uuid": "365bfa21803249ee9b634fe890c9d127"}, {"id": 2, "name": "OfflinePlayer", "uuid": null}]}`},
		{name: "empty", status: 200, body: `{"meta": {"execute_offline": false, "next_check": 60, "more": false}, "players": []}`},
	},
	// QueueController::getOfflineCommands: player.id cast to string, uuid null
	// for MinecraftOffline, meta = json_decode(username meta) (null when empty);
	// payment/package are nullable int columns.
	"getOfflineCommands": {
		{name: "commands", status: 200, body: `{"meta": {"limited": true}, "commands": [
			{"id": 11, "command": "say Thanks {username}", "payment": 1001, "package": 6276316, "conditions": {"delay": 0},
			 "player": {"id": "1", "name": "TebexDev", "uuid": "365bfa21803249ee9b634fe890c9d127", "meta": {"avatar": "https://example.com/a.png"}}},
			{"id": 12, "command": "lp user {id} parent remove vip", "payment": null, "package": null, "conditions": {"delay": 60},
			 "player": {"id": "2", "name": "OfflinePlayer", "uuid": null, "meta": null}}]}`},
		{name: "empty", status: 200, body: `{"meta": {"limited": false}, "commands": []}`},
	},
	// QueueController::getPlayerCommands: player.id is the username's own id.
	"getOnlineCommands": {
		{name: "commands", status: 200, body: `{"player": {"id": "365bfa21803249ee9b634fe890c9d127", "username": "TebexDev", "meta": {"avatar": "https://example.com/a.png"}},
			"commands": [{"id": 21, "command": "give {username} diamond 1", "payment": 1001, "package": 6276316, "conditions": {"delay": 0, "slots": 1}},
			             {"id": 22, "command": "say hi", "payment": null, "package": null, "conditions": {"delay": 5, "slots": 0}}]}`},
		{name: "null meta, no commands", status: 200, body: `{"player": {"id": "76561198000000000", "username": "TebexDev", "meta": null}, "commands": []}`},
	},
	// QueueController::deleteCommands: $this->response->noContent().
	"deleteCommands": {{name: "no content", status: 204}},

	// ListingController::getListing: price via number_format (string), sale
	// discount via round() (float), image via getImageUrl() (URL or false),
	// gui_item is the column (string) or the int default 54 / 339.
	"getListing": {
		{name: "listing", status: 200, body: `{"categories": [{"id": 2678688, "order": 1, "name": "Ranks", "only_subcategories": false,
			"subcategories": [{"id": 2678689, "order": 0, "name": "VIP Ranks", "gui_item": 54, "packages": [
				{"id": 6276318, "order": 0, "name": "VIP+", "price": "20.00", "sale": {"active": false, "discount": 0.0}, "image": false, "gui_item": 339}]}],
			"packages": [
				{"id": 6276316, "order": 0, "name": "VIP", "price": "10.00", "sale": {"active": true, "discount": 2.5},
				 "image": "https://dunb17ur4ymx4.cloudfront.net/packages/images/vip.png", "gui_item": "DIAMOND"},
				{"id": 6276317, "order": 1, "name": "Coins", "price": "1.00", "sale": {"active": false, "discount": 0}, "image": false, "gui_item": 339}],
			"gui_item": "CHEST"}]}`},
		{name: "empty", status: 200, body: `{"categories": []}`},
	},

	// PackageController::getAll: an array of PackageTransformer output.
	"getPackages": {
		{name: "packages", status: 200, body: `[` + packageVerbose + `, ` + packagePlain + `]`},
		{name: "empty", status: 200, body: `[]`},
	},
	"getPackage": {
		{name: "plain", status: 200, body: packagePlain},
		{name: "full", status: 200, body: packageVerbose},
	},
	// PackageController::putUpdatePackage returns nothing: Laravel sends an empty 200.
	"updatePackage": {{name: "empty 200", status: 200, body: "", ct: "text/html; charset=UTF-8"}},

	// CheckoutController::generateLink.
	"createCheckoutUrl": {
		{name: "basket", status: 201, body: `{"url": "https://example.tebex.io/checkout/basket/abc", "expires": "2025-01-27T12:00:00+00:00", "ident": "c00sxt-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c"}`},
		{name: "no basket", status: 201, body: `{"url": "https://tbx.io/abc", "expires": "2025-01-27T12:00:00+00:00", "ident": null}`},
	},

	// PaymentController::getIndex: an array of PaymentTransformer output.
	"getPayments": {
		{name: "payments", status: 200, body: `[` + paymentComplete + `, ` + paymentNoPlayer + `, ` + paymentNullUUID + `]`},
		{name: "empty", status: 200, body: `[]`},
	},
	// PaymentController::getIndexPaged: LengthAwarePaginator::toArray() without
	// "links"; simplePaginate() leaves out total, last_page and last_page_url.
	"getPaymentsPaged": {
		{name: "full", status: 200, body: `{"current_page": 1, "data": [` + paymentComplete + `], "first_page_url": "https://plugin.tebex.io/payments?paged=1&page=1",
			"from": 1, "last_page": 2, "last_page_url": "https://plugin.tebex.io/payments?paged=1&page=2", "next_page_url": "https://plugin.tebex.io/payments?paged=1&page=2",
			"path": "https://plugin.tebex.io/payments", "per_page": 25, "prev_page_url": null, "to": 25, "total": 26}`},
		{name: "simple", status: 200, body: `{"current_page": 2, "data": [` + paymentNoPlayer + `], "first_page_url": "https://plugin.tebex.io/payments?paged=1&page=1",
			"from": 26, "next_page_url": null, "path": "https://plugin.tebex.io/payments", "per_page": 25, "prev_page_url": "https://plugin.tebex.io/payments?paged=1&page=1", "to": 26}`},
		{name: "empty", status: 200, body: `{"current_page": 1, "data": [], "first_page_url": "https://plugin.tebex.io/payments?paged=1&page=1",
			"from": null, "last_page": 1, "last_page_url": "https://plugin.tebex.io/payments?paged=1&page=1", "next_page_url": null,
			"path": "https://plugin.tebex.io/payments", "per_page": 25, "prev_page_url": null, "to": null, "total": 0}`},
	},
	// PaymentController::getPaymentFields -> Package::getOptions(): built-in fields
	// use string ids; variables use the int variable id. "rules" is [] for the
	// Discord and Epic fields; "options"/"textValidation" are false when unused.
	"getPaymentFields": {
		{name: "every field type", status: 200, body: `[
			{"id": "price", "name": "price", "value": "Custom Price", "description": "Custom Price", "type": "numeric", "rules": {"min_length": 1, "max_length": 100}},
			{"id": "server", "name": "server", "description": "Select a server to run commands on", "type": "dropdown", "options": [{"label": "Lobby", "value": 456, "id": 456}]},
			{"id": "discord_id", "name": "discord_id", "description": "Login with Discord so that we can identify you", "type": "discord_id", "rules": []},
			{"id": "epic_id", "name": "epic_id", "description": "Optionally enter your Epic ID if you are using an Epic Games account", "type": "epic_id", "rules": []},
			{"id": 5, "name": "nickname", "description": "Your nickname", "type": "text", "options": false,
			 "textValidation": {"variable_id": 5, "letters": 1, "numbers": 1, "spaces": 0, "specials": 0, "max_length": 100, "min_length": 0},
			 "rules": {"min_length": 0, "max_length": 16, "allow_colors": 0}},
			{"id": 6, "name": "colour", "description": "Pick a colour", "type": "dropdown", "options": [{"id": 1, "label": "Red", "value": "red", "price": "0.50"}],
			 "textValidation": false, "rules": {"min_length": 0, "max_length": 0, "allow_colors": 1}},
			{"id": 7, "name": "gift_to", "description": "Gift to", "type": "username", "options": false, "textValidation": false,
			 "rules": {"min_length": 0, "max_length": 0, "allow_colors": 0}, "usernameValidation": {"game_type_id": 1}}]`},
		{name: "no fields", status: 200, body: `[]`},
	},
	"getPayment": {{name: "payment", status: 200, body: paymentComplete}, {name: "no player", status: 200, body: paymentNoPlayer}},
	// postCreatePayment / putPaymentModify: response()->json()->setStatusCode(204).
	"createPayment": {{name: "no content", status: 204}},
	"updatePayment": {{name: "no content", status: 204}},
	// postAddPaymentNote: response()->json()->setStatusCode(201) sends "[]".
	"addPaymentNote": {{name: "created", status: 201, body: `[]`}},

	// UserController::getInformation: meta is json_encode()d (a string),
	// payments are raw columns, purchaseTotals is [] when there are none.
	"getPlayerLookup": {
		{name: "totals", status: 200, body: `{"player": {"id": "76561198000000000", "username": "TebexDev", "meta": "{\"avatar\":\"https://example.com/a.png\"}", "plugin_username_id": 1},
			"banCount": 1, "chargebackRate": 33.0, "payments": [{"txn_id": "tbx-1", "time": 1737979200, "price": 10.5, "currency": "GBP", "status": 1},
			{"txn_id": "tbx-2", "time": 1737979300, "price": 5, "currency": "GBP", "status": 3}], "purchaseTotals": {"GBP": 10.5}}`},
		{name: "no payments", status: 200, body: `{"player": {"id": "76561198000000001", "username": "NewPlayer", "meta": "null", "plugin_username_id": 2},
			"banCount": 0, "chargebackRate": 0, "payments": [], "purchaseTotals": []}`},
	},
	// PlayerController::getPackages.
	"getPlayerPackages": {
		{name: "packages", status: 200, body: `[{"txn_id": "tbx-1", "date": "2025-01-27T12:00:00+00:00", "quantity": 1, "package": {"id": 6276316, "name": "VIP"}}]`},
		{name: "none", status: 200, body: `[]`},
	},
	// EventController::create: response('', 204).
	"sendEvents": {{name: "no content", status: 204}},

	// CouponController::all: hand-built pagination + transformer output.
	"getCoupons": {
		{name: "page", status: 200, body: `{"pagination": {"totalResults": 26, "currentPage": 1, "lastPage": 2, "previous": null, "next": "https://plugin.tebex.io/coupons?page=2"}, "data": [` + coupon + `]}`},
		{name: "empty", status: 200, body: `{"pagination": {"totalResults": 0, "currentPage": 1, "lastPage": 1, "previous": null, "next": null}, "data": []}`},
	},
	// view/create: Dingo item() with Fractal's DataArraySerializer -> {"data": ...}.
	"getCoupon":          {{name: "coupon", status: 200, body: `{"data": ` + coupon + `}`}},
	"createCoupon":       {{name: "coupon", status: 200, body: `{"data": ` + coupon + `}`}},
	"deleteCoupon":       {{name: "no content", status: 204}},
	"deleteCouponByCode": {{name: "no content", status: 204}},

	// GiftCardController::all through TransformationService (Fractal): meta only
	// when paginated; links is [] when there is no other page.
	"getGiftCards": {
		{name: "unpaginated", status: 200, body: `{"data": [` + giftCard + `, ` + giftCardExpiring + `]}`},
		{name: "paginated, more pages", status: 200, body: `{"data": [` + giftCard + `], "meta": {"pagination": {"total": 26, "count": 25, "per_page": 25, "current_page": 1, "total_pages": 2,
			"links": {"next": "https://plugin.tebex.io/gift-cards?paginated=true&page=2"}}}}`},
		{name: "paginated, one page", status: 200, body: `{"data": [], "meta": {"pagination": {"total": 0, "count": 0, "per_page": 25, "current_page": 1, "total_pages": 0, "links": []}}}`},
	},
	"getGiftCard":    {{name: "gift card", status: 200, body: `{"data": ` + giftCard + `}`}},
	"lookupGiftCard": {{name: "gift card", status: 200, body: `{"data": ` + giftCardExpiring + `}`}},
	"createGiftCard": {{name: "gift card", status: 200, body: `{"data": ` + giftCard + `}`}},
	"topUpGiftCard":  {{name: "gift card", status: 200, body: `{"data": ` + giftCard + `}`}},
	"voidGiftCard":   {{name: "gift card", status: 200, body: `{"data": ` + giftCardExpiring + `}`}},

	// BanController: Dingo collection()/item() -> {"data": ...}.
	"getBans": {
		{name: "bans", status: 200, body: `{"data": [` + banPlayer + `, ` + banIP + `]}`},
		{name: "empty", status: 200, body: `{"data": []}`},
	},
	"createBan": {{name: "player ban", status: 200, body: `{"data": ` + banPlayer + `}`}, {name: "IP ban", status: 200, body: `{"data": ` + banIP + `}`}},
	"deleteBan": {{name: "no content", status: 204}},

	// SaleController::all.
	"getSales": {
		{name: "sales", status: 200, body: `{"data": [{"id": 1, "name": "Summer", "effective": {"type": "package", "packages": [6276316], "categories": []},
			"discount": {"type": "percentage", "percentage": 10.0, "value": 0.0}, "start": 1735689600, "expire": 1767225599, "order": 0},
			{"id": 2, "name": "Flat", "effective": {"type": "all", "packages": [], "categories": []},
			"discount": {"type": "amount", "percentage": 0.0, "value": 2.5}, "start": 1735689600, "expire": 1767225599, "order": 1}]}`},
		{name: "none", status: 200, body: `{"data": []}`},
	},

	// CommunitygoalController: the raw Eloquent model (decimal columns as
	// strings, tinyint as int, serializeDate() for the timestamps).
	"getCommunityGoals": {
		{name: "goals", status: 200, body: `[
			{"id": 7, "created_at": "2025-01-27 12:00:00", "updated_at": "2025-01-27 12:00:00", "account": 123, "name": "Server upgrade",
			 "description": "Help us pay for a new server.", "image": null, "target": "100.00", "current": "25.00", "repeatable": 0,
			 "last_achieved": null, "times_achieved": 0, "status": "active", "sale": 0},
			{"id": 8, "created_at": "2025-01-01 00:00:00", "updated_at": "2025-01-20 00:00:00", "account": 123, "name": "Double XP",
			 "description": "", "image": "goal.png", "target": "50.00", "current": "50.00", "repeatable": 1,
			 "last_achieved": "2025-01-20 00:00:00", "times_achieved": 3, "status": "completed", "sale": 99}]`},
		{name: "none", status: 200, body: `[]`},
	},
	"getCommunityGoal": {{name: "goal", status: 200, body: `{"id": 7, "created_at": "2025-01-27 12:00:00", "updated_at": "2025-01-27 12:00:00", "account": 123,
		"name": "Server upgrade", "description": "", "image": null, "target": "100.00", "current": "0.00", "repeatable": 0,
		"last_achieved": null, "times_achieved": 0, "status": "disabled", "sale": 0}`}},
}
