# Documentation for Tebex Plugin API

<a name="documentation-for-api-endpoints"></a>
## Documentation for API Endpoints

All URIs are relative to *https://plugin.tebex.io*

| Class | Method | HTTP request | Description |
|------------ | ------------- | ------------- | -------------|
| *AnalyticsApi* | [**sendStartupAnalytics**](Apis/AnalyticsApi.md#sendstartupanalytics) | **POST** /analytics/startup | Reports that the plugin started. |
| *BansApi* | [**createBan**](Apis/BansApi.md#createban) | **POST** /bans | Bans a player or IP address from the webstore. |
*BansApi* | [**deleteBan**](Apis/BansApi.md#deleteban) | **DELETE** /bans/{player} | Removes a player's ban. |
*BansApi* | [**getBans**](Apis/BansApi.md#getbans) | **GET** /bans | Gets the webstore's bans. |
| *CheckoutApi* | [**createCheckoutUrl**](Apis/CheckoutApi.md#createcheckouturl) | **POST** /checkout | Creates a checkout link for a player. |
| *CommunityGoalsApi* | [**getCommunityGoal**](Apis/CommunityGoalsApi.md#getcommunitygoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal. |
*CommunityGoalsApi* | [**getCommunityGoals**](Apis/CommunityGoalsApi.md#getcommunitygoals) | **GET** /community_goals | Gets the webstore's community goals. |
| *CouponsApi* | [**createCoupon**](Apis/CouponsApi.md#createcoupon) | **POST** /coupons | Creates a coupon. |
*CouponsApi* | [**deleteCoupon**](Apis/CouponsApi.md#deletecoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon. |
*CouponsApi* | [**deleteCouponByCode**](Apis/CouponsApi.md#deletecouponbycode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code. |
*CouponsApi* | [**getCoupon**](Apis/CouponsApi.md#getcoupon) | **GET** /coupons/{couponId} | Gets a coupon. |
*CouponsApi* | [**getCoupons**](Apis/CouponsApi.md#getcoupons) | **GET** /coupons | Gets the webstore's coupons, 25 per page. |
| *EventsApi* | [**sendEvents**](Apis/EventsApi.md#sendevents) | **POST** /events | Reports player events, such as joins. |
| *GiftCardsApi* | [**createGiftCard**](Apis/GiftCardsApi.md#creategiftcard) | **POST** /gift-cards | Creates a gift card. |
*GiftCardsApi* | [**getGiftCard**](Apis/GiftCardsApi.md#getgiftcard) | **GET** /gift-cards/{giftCardId} | Gets a gift card. |
*GiftCardsApi* | [**getGiftCards**](Apis/GiftCardsApi.md#getgiftcards) | **GET** /gift-cards | Gets the webstore's gift cards. |
*GiftCardsApi* | [**lookupGiftCard**](Apis/GiftCardsApi.md#lookupgiftcard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code. |
*GiftCardsApi* | [**topUpGiftCard**](Apis/GiftCardsApi.md#topupgiftcard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card. |
*GiftCardsApi* | [**voidGiftCard**](Apis/GiftCardsApi.md#voidgiftcard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card. |
| *InformationApi* | [**getWebstoreInfo**](Apis/InformationApi.md#getwebstoreinfo) | **GET** /information | Gets the webstore and game server that the secret key belongs to. |
*InformationApi* | [**setServerInformation**](Apis/InformationApi.md#setserverinformation) | **POST** /information | Sends information about the game server. |
| *ListingApi* | [**getListing**](Apis/ListingApi.md#getlisting) | **GET** /listing | Gets the categories and packages for the in-game store. |
| *PackagesApi* | [**getPackage**](Apis/PackagesApi.md#getpackage) | **GET** /package/{packageId} | Gets a package. |
*PackagesApi* | [**getPackages**](Apis/PackagesApi.md#getpackages) | **GET** /packages | Gets all of the webstore's packages. |
*PackagesApi* | [**updatePackage**](Apis/PackagesApi.md#updatepackage) | **PUT** /package/{packageId} | Updates a package's name, price or disabled state. |
| *PaymentsApi* | [**addPaymentNote**](Apis/PaymentsApi.md#addpaymentnote) | **POST** /payments/{transactionId}/note | Adds a note to a payment. |
*PaymentsApi* | [**createPayment**](Apis/PaymentsApi.md#createpayment) | **POST** /payments | Creates a manual payment. |
*PaymentsApi* | [**getPayment**](Apis/PaymentsApi.md#getpayment) | **GET** /payments/{transactionId} | Gets a payment by its transaction ID. |
*PaymentsApi* | [**getPaymentFields**](Apis/PaymentsApi.md#getpaymentfields) | **GET** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package. |
*PaymentsApi* | [**getPayments**](Apis/PaymentsApi.md#getpayments) | **GET** /payments | Gets the latest completed payments. |
*PaymentsApi* | [**getPaymentsPaged**](Apis/PaymentsApi.md#getpaymentspaged) | **GET** /payments?paged&#x3D;1 | Gets all payments, 25 per page. |
*PaymentsApi* | [**updatePayment**](Apis/PaymentsApi.md#updatepayment) | **PUT** /payments/{transactionId} | Updates a payment's username or status. |
| *PlatformApi* | [**getLatestPluginVersion**](Apis/PlatformApi.md#getlatestpluginversion) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform. |
*PlatformApi* | [**ping**](Apis/PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable. |
| *PlayersApi* | [**getPlayerLookup**](Apis/PlayersApi.md#getplayerlookup) | **GET** /user/{player} | Looks up a player's purchase history and bans. |
*PlayersApi* | [**getPlayerPackages**](Apis/PlayersApi.md#getplayerpackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns. |
| *QueueApi* | [**deleteCommands**](Apis/QueueApi.md#deletecommands) | **DELETE** /queue | Removes commands from the queue after they have run. |
*QueueApi* | [**getDuePlayers**](Apis/QueueApi.md#getdueplayers) | **GET** /queue | Gets the players who have commands waiting to run. |
*QueueApi* | [**getOfflineCommands**](Apis/QueueApi.md#getofflinecommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online. |
*QueueApi* | [**getOnlineCommands**](Apis/QueueApi.md#getonlinecommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player. |
| *SalesApi* | [**getSales**](Apis/SalesApi.md#getsales) | **GET** /sales | Gets the webstore's active sales. |


<a name="documentation-for-models"></a>
## Documentation for Models

 - [AccountInfo](./Models/AccountInfo.md)
 - [Ban](./Models/Ban.md)
 - [BanResponse](./Models/BanResponse.md)
 - [Ban_user](./Models/Ban_user.md)
 - [BansResponse](./Models/BansResponse.md)
 - [CheckoutRequest](./Models/CheckoutRequest.md)
 - [CheckoutUrl](./Models/CheckoutUrl.md)
 - [CommandPlayer](./Models/CommandPlayer.md)
 - [CommunityGoal](./Models/CommunityGoal.md)
 - [Coupon](./Models/Coupon.md)
 - [CouponResponse](./Models/CouponResponse.md)
 - [Coupon_discount](./Models/Coupon_discount.md)
 - [Coupon_effective](./Models/Coupon_effective.md)
 - [Coupon_expire](./Models/Coupon_expire.md)
 - [CouponsPage](./Models/CouponsPage.md)
 - [CreateBanRequest](./Models/CreateBanRequest.md)
 - [CreateCouponRequest](./Models/CreateCouponRequest.md)
 - [CreateGiftCardRequest](./Models/CreateGiftCardRequest.md)
 - [CreatePaymentRequest](./Models/CreatePaymentRequest.md)
 - [CreatePaymentRequest_packages_inner](./Models/CreatePaymentRequest_packages_inner.md)
 - [Currency](./Models/Currency.md)
 - [DeleteCommandsRequest](./Models/DeleteCommandsRequest.md)
 - [DuePlayer](./Models/DuePlayer.md)
 - [DuePlayersResponse](./Models/DuePlayersResponse.md)
 - [DuePlayersResponse_meta](./Models/DuePlayersResponse_meta.md)
 - [Error](./Models/Error.md)
 - [Event](./Models/Event.md)
 - [GiftCard](./Models/GiftCard.md)
 - [GiftCardResponse](./Models/GiftCardResponse.md)
 - [GiftCard_balance](./Models/GiftCard_balance.md)
 - [GiftCardsResponse](./Models/GiftCardsResponse.md)
 - [GiftCardsResponse_meta](./Models/GiftCardsResponse_meta.md)
 - [GiftCardsResponse_meta_pagination](./Models/GiftCardsResponse_meta_pagination.md)
 - [LimitPeriod](./Models/LimitPeriod.md)
 - [ListingCategory](./Models/ListingCategory.md)
 - [ListingPackage](./Models/ListingPackage.md)
 - [ListingPackage_sale](./Models/ListingPackage_sale.md)
 - [ListingResponse](./Models/ListingResponse.md)
 - [ListingSubcategory](./Models/ListingSubcategory.md)
 - [OfflineCommand](./Models/OfflineCommand.md)
 - [OfflineCommand_conditions](./Models/OfflineCommand_conditions.md)
 - [OfflineCommandsResponse](./Models/OfflineCommandsResponse.md)
 - [OfflineCommandsResponse_meta](./Models/OfflineCommandsResponse_meta.md)
 - [OnlineCommand](./Models/OnlineCommand.md)
 - [OnlineCommand_conditions](./Models/OnlineCommand_conditions.md)
 - [OnlineCommandsResponse](./Models/OnlineCommandsResponse.md)
 - [OnlineCommandsResponse_player](./Models/OnlineCommandsResponse_player.md)
 - [Package](./Models/Package.md)
 - [Package_category](./Models/Package_category.md)
 - [Pagination](./Models/Pagination.md)
 - [Payment](./Models/Payment.md)
 - [PaymentField](./Models/PaymentField.md)
 - [PaymentField_usernameValidation](./Models/PaymentField_usernameValidation.md)
 - [PaymentNoteRequest](./Models/PaymentNoteRequest.md)
 - [PaymentStatus](./Models/PaymentStatus.md)
 - [Payment_gateway](./Models/Payment_gateway.md)
 - [Payment_notes_inner](./Models/Payment_notes_inner.md)
 - [Payment_packages_inner](./Models/Payment_packages_inner.md)
 - [Payment_player](./Models/Payment_player.md)
 - [PaymentsPage](./Models/PaymentsPage.md)
 - [PlayerLookup](./Models/PlayerLookup.md)
 - [PlayerLookup_payments_inner](./Models/PlayerLookup_payments_inner.md)
 - [PlayerLookup_player](./Models/PlayerLookup_player.md)
 - [PlayerPackage](./Models/PlayerPackage.md)
 - [PlayerPackage_package](./Models/PlayerPackage_package.md)
 - [PluginVersion](./Models/PluginVersion.md)
 - [Sale](./Models/Sale.md)
 - [Sale_discount](./Models/Sale_discount.md)
 - [Sale_effective](./Models/Sale_effective.md)
 - [SalesResponse](./Models/SalesResponse.md)
 - [ServerInfo](./Models/ServerInfo.md)
 - [TopUpGiftCardRequest](./Models/TopUpGiftCardRequest.md)
 - [UpdatePackageRequest](./Models/UpdatePackageRequest.md)
 - [UpdatePaymentRequest](./Models/UpdatePaymentRequest.md)
 - [WebstoreInformation](./Models/WebstoreInformation.md)
 - [WebstoreInformation_analytics](./Models/WebstoreInformation_analytics.md)
 - [WebstoreInformation_analytics_internal](./Models/WebstoreInformation_analytics_internal.md)


<a name="documentation-for-authorization"></a>
## Documentation for Authorization

<a name="TebexSecret"></a>
### TebexSecret

- **Type**: API key
- **API key parameter name**: X-Tebex-Secret
- **Location**: HTTP header

