1.0.0
-----
**Added**

- The full Plugin API, documented from the backend (TebexStorePlugin):
  - Platform: `ping`, `getLatestPluginVersion` (`/versions/{platform}`). No secret key is needed.
  - Information: `getWebstoreInfo`, `setServerInformation`.
  - Queue: `getDuePlayers`, `getOfflineCommands`, `getOnlineCommands`, `deleteCommands`.
  - Listing: `getListing`.
  - Packages: `getPackages`, `getPackage`, `updatePackage`.
  - Checkout: `createCheckoutUrl`.
  - Payments: `getPayments`, `getPaymentsPaged`, `getPayment`, `getPaymentFields`, `createPayment`, `updatePayment`, `addPaymentNote`.
  - Players: `getPlayerLookup` (`/user/{player}`), `getPlayerPackages`.
  - Events: `sendEvents`.
  - Coupons: `getCoupons`, `getCoupon`, `createCoupon`, `deleteCoupon`, `deleteCouponByCode`.
  - Gift cards: `getGiftCards`, `getGiftCard`, `lookupGiftCard`, `createGiftCard`, `topUpGiftCard`, `voidGiftCard`.
  - Bans: `getBans`, `createBan`, `deleteBan`.
  - Sales: `getSales`.
  - Community goals: `getCommunityGoals`, `getCommunityGoal`.
  - Analytics: `sendStartupAnalytics`.
- `TebexSecret` security scheme: the game server's secret key in the `X-Tebex-Secret` header. Every operation documents its 403 response.
- `Error` schema (`error_code`, `error_message`) for error responses.
- SDKs for Python, PHP, Java, JavaScript, TypeScript, Go, C#, C++ (Unreal Engine 4), Markdown docs, OpenAPI and a Postman collection.

**Changed**

- The server URL is `https://plugin.tebex.io`. It was `https://plugin.tebex.io/api`, which the API does not serve.
- Fields the API returns with more than one JSON type have no type in the spec, so every SDK accepts each form:
  - `image`: a URL or `false`.
  - `gui_item` on the listing: a string or an integer default.
  - `create_giftcard`: a number or `false`.
  - PaymentField `id`, `options`, `textValidation` and `rules`.
  - `purchaseTotals`: an object or `[]`.
  - Gift card pagination `links`: an object or `[]`.
- Field types, nullability and required keys now match the backend. Examples:
  - `OnlineCommand.command` is a string.
  - Offline command `player.id` is a string.
  - `DuePlayer.uuid` is nullable.
  - `Payment.amount` is a string.
