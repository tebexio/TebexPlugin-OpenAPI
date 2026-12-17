package funcs

import TebexPlugin "github.com/tebexio/TebexPlugin"

// BuildRegistry returns every SDK operation, keyed by operationId. Each entry is
// {OperationId, Spec{HttpMethod, Endpoint, Status, Expected}, Do}, where Do is a
// named function declared in its own file in this package.
func BuildRegistry() map[string]SdkOperation {
	entries := []SdkOperation{
		// ---- Platform (no secret key) ----
		{"ping", Spec{"GET", "/ping", 200, nil}, ping},
		{"getLatestPluginVersion", Spec{"GET", "/versions/{platform}", 200, TebexPlugin.PluginVersion{}}, getLatestPluginVersion},

		// ---- Read-only (GET) ----
		{"getWebstoreInfo", Spec{"GET", "/information", 200, TebexPlugin.WebstoreInformation{}}, getWebstoreInfo},
		{"getDuePlayers", Spec{"GET", "/queue", 200, TebexPlugin.DuePlayersResponse{}}, getDuePlayers},
		{"getOfflineCommands", Spec{"GET", "/queue/offline-commands", 200, TebexPlugin.OfflineCommandsResponse{}}, getOfflineCommands},
		{"getOnlineCommands", Spec{"GET", "/queue/online-commands/{playerId}", 200, TebexPlugin.OnlineCommandsResponse{}}, getOnlineCommands},
		{"getListing", Spec{"GET", "/listing", 200, TebexPlugin.ListingResponse{}}, getListing},
		{"getPackages", Spec{"GET", "/packages", 200, TebexPlugin.Package{}}, getPackages},
		{"getPackage", Spec{"GET", "/package/{packageId}", 200, TebexPlugin.Package{}}, getPackage},
		{"getPayments", Spec{"GET", "/payments", 200, TebexPlugin.Payment{}}, getPayments},
		{"getPaymentsPaged", Spec{"GET", "/payments?paged=1", 200, TebexPlugin.PaymentsPage{}}, getPaymentsPaged},
		{"getPaymentFields", Spec{"GET", "/payments/fields/{packageId}", 200, TebexPlugin.PaymentField{}}, getPaymentFields},
		{"getPayment", Spec{"GET", "/payments/{transactionId}", 200, TebexPlugin.Payment{}}, getPayment},
		{"getPlayerLookup", Spec{"GET", "/user/{player}", 200, TebexPlugin.PlayerLookup{}}, getPlayerLookup},
		{"getPlayerPackages", Spec{"GET", "/player/{playerId}/packages", 200, TebexPlugin.PlayerPackage{}}, getPlayerPackages},
		{"getCoupons", Spec{"GET", "/coupons", 200, TebexPlugin.CouponsPage{}}, getCoupons},
		{"getCoupon", Spec{"GET", "/coupons/{couponId}", 200, TebexPlugin.CouponResponse{}}, getCoupon},
		{"getGiftCards", Spec{"GET", "/gift-cards", 200, TebexPlugin.GiftCardsResponse{}}, getGiftCards},
		{"getGiftCard", Spec{"GET", "/gift-cards/{giftCardId}", 200, TebexPlugin.GiftCardResponse{}}, getGiftCard},
		{"lookupGiftCard", Spec{"GET", "/gift-cards/lookup/{code}", 200, TebexPlugin.GiftCardResponse{}}, lookupGiftCard},
		{"getBans", Spec{"GET", "/bans", 200, TebexPlugin.BansResponse{}}, getBans},
		{"getSales", Spec{"GET", "/sales", 200, TebexPlugin.SalesResponse{}}, getSales},
		{"getCommunityGoals", Spec{"GET", "/community_goals", 200, TebexPlugin.CommunityGoal{}}, getCommunityGoals},
		{"getCommunityGoal", Spec{"GET", "/community_goals/{communityGoalId}", 200, TebexPlugin.CommunityGoal{}}, getCommunityGoal},

		// ---- Mutating (POST/PUT/DELETE) ----
		{"setServerInformation", Spec{"POST", "/information", 204, nil}, setServerInformation},
		{"sendStartupAnalytics", Spec{"POST", "/analytics/startup", 201, nil}, sendStartupAnalytics},
		{"deleteCommands", Spec{"DELETE", "/queue", 204, nil}, deleteCommands},
		{"updatePackage", Spec{"PUT", "/package/{packageId}", 200, nil}, updatePackage},
		{"createCheckoutUrl", Spec{"POST", "/checkout", 201, TebexPlugin.CheckoutUrl{}}, createCheckoutUrl},
		{"createPayment", Spec{"POST", "/payments", 204, nil}, createPayment},
		{"updatePayment", Spec{"PUT", "/payments/{transactionId}", 204, nil}, updatePayment},
		{"addPaymentNote", Spec{"POST", "/payments/{transactionId}/note", 201, nil}, addPaymentNote},
		{"sendEvents", Spec{"POST", "/events", 204, nil}, sendEvents},
		{"createCoupon", Spec{"POST", "/coupons", 200, TebexPlugin.CouponResponse{}}, createCoupon},
		{"deleteCoupon", Spec{"DELETE", "/coupons/{couponId}", 204, nil}, deleteCoupon},
		{"deleteCouponByCode", Spec{"DELETE", "/coupons/{code}/code", 204, nil}, deleteCouponByCode},
		{"createGiftCard", Spec{"POST", "/gift-cards", 200, TebexPlugin.GiftCardResponse{}}, createGiftCard},
		{"topUpGiftCard", Spec{"PUT", "/gift-cards/{giftCardId}", 200, TebexPlugin.GiftCardResponse{}}, topUpGiftCard},
		{"voidGiftCard", Spec{"DELETE", "/gift-cards/{giftCardId}", 200, TebexPlugin.GiftCardResponse{}}, voidGiftCard},
		{"createBan", Spec{"POST", "/bans", 200, TebexPlugin.BanResponse{}}, createBan},
		{"deleteBan", Spec{"DELETE", "/bans/{player}", 204, nil}, deleteBan},
	}

	m := make(map[string]SdkOperation, len(entries))
	for _, e := range entries {
		m[e.OperationId] = e
	}
	return m
}
