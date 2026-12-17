# TebexPlugin

The Plugin API is used by game server plugins to deliver purchases (by running commands on the game server)
and to manage a webstore from the game server.

A plugin implementing this API should, at minimum:
1. Call `GET /information` on startup to check the secret key and read the store and server details.
2. Poll `GET /queue` every `meta.next_check` seconds.
3. When `meta.execute_offline` is true, fetch `GET /queue/offline-commands` and run those commands.
4. For each player in `players` who is online, fetch `GET /queue/online-commands/{playerId}` and run those
   commands (respecting `conditions.delay` and `conditions.slots`).
5. Report each command that ran with `DELETE /queue`. Commands that are not deleted are returned again.

## Authentication
Every endpoint except `/ping` and `/versions/{platform}` needs the game server's secret key in the
`X-Tebex-Secret` header. The key is in the webstore's control panel under Game Servers. The legacy
`X-Buycraft-Secret` header is also accepted. A missing, unknown or deleted-store key returns `403`.

## Transport
Requests must use HTTPS. A plain HTTP request is rejected with `400` (\"All requests to this API must be
sent over HTTPS.\").

## Errors
Errors raised by the endpoints return `{\"error_code\": <status>, \"error_message\": \"<message>\"}`. Not-found
errors raised by the framework use the same shape with a generic message (\"An error occurred while
processing this request. Please try again.\").


## Installation & Usage

### Requirements

PHP 7.4 and later.
Should also work with PHP 8.0.

### Composer

To install the bindings via [Composer](https://getcomposer.org/), add the following to `composer.json`:

```json
{
  "repositories": [
    {
      "type": "vcs",
      "url": "https://github.com/GIT_USER_ID/GIT_REPO_ID.git"
    }
  ],
  "require": {
    "GIT_USER_ID/GIT_REPO_ID": "*@dev"
  }
}
```

Then run `composer install`

### Manual Installation

Download the files and include `autoload.php`:

```php
<?php
require_once('/path/to/TebexPlugin/vendor/autoload.php');
```

## Getting Started

Please follow the [installation procedure](#installation--usage) and then run the following:

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\AnalyticsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$request_body = NULL; // array<string,mixed>

try {
    $apiInstance->sendStartupAnalytics($request_body);
} catch (Exception $e) {
    echo 'Exception when calling AnalyticsApi->sendStartupAnalytics: ', $e->getMessage(), PHP_EOL;
}

```

## API Endpoints

All URIs are relative to *https://plugin.tebex.io*

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
*AnalyticsApi* | [**sendStartupAnalytics**](docs/Api/AnalyticsApi.md#sendstartupanalytics) | **POST** /analytics/startup | Reports that the plugin started.
*BansApi* | [**createBan**](docs/Api/BansApi.md#createban) | **POST** /bans | Bans a player or IP address from the webstore.
*BansApi* | [**deleteBan**](docs/Api/BansApi.md#deleteban) | **DELETE** /bans/{player} | Removes a player&#39;s ban.
*BansApi* | [**getBans**](docs/Api/BansApi.md#getbans) | **GET** /bans | Gets the webstore&#39;s bans.
*CheckoutApi* | [**createCheckoutUrl**](docs/Api/CheckoutApi.md#createcheckouturl) | **POST** /checkout | Creates a checkout link for a player.
*CommunityGoalsApi* | [**getCommunityGoal**](docs/Api/CommunityGoalsApi.md#getcommunitygoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal.
*CommunityGoalsApi* | [**getCommunityGoals**](docs/Api/CommunityGoalsApi.md#getcommunitygoals) | **GET** /community_goals | Gets the webstore&#39;s community goals.
*CouponsApi* | [**createCoupon**](docs/Api/CouponsApi.md#createcoupon) | **POST** /coupons | Creates a coupon.
*CouponsApi* | [**deleteCoupon**](docs/Api/CouponsApi.md#deletecoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon.
*CouponsApi* | [**deleteCouponByCode**](docs/Api/CouponsApi.md#deletecouponbycode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code.
*CouponsApi* | [**getCoupon**](docs/Api/CouponsApi.md#getcoupon) | **GET** /coupons/{couponId} | Gets a coupon.
*CouponsApi* | [**getCoupons**](docs/Api/CouponsApi.md#getcoupons) | **GET** /coupons | Gets the webstore&#39;s coupons, 25 per page.
*EventsApi* | [**sendEvents**](docs/Api/EventsApi.md#sendevents) | **POST** /events | Reports player events, such as joins.
*GiftCardsApi* | [**createGiftCard**](docs/Api/GiftCardsApi.md#creategiftcard) | **POST** /gift-cards | Creates a gift card.
*GiftCardsApi* | [**getGiftCard**](docs/Api/GiftCardsApi.md#getgiftcard) | **GET** /gift-cards/{giftCardId} | Gets a gift card.
*GiftCardsApi* | [**getGiftCards**](docs/Api/GiftCardsApi.md#getgiftcards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards.
*GiftCardsApi* | [**lookupGiftCard**](docs/Api/GiftCardsApi.md#lookupgiftcard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code.
*GiftCardsApi* | [**topUpGiftCard**](docs/Api/GiftCardsApi.md#topupgiftcard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card.
*GiftCardsApi* | [**voidGiftCard**](docs/Api/GiftCardsApi.md#voidgiftcard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card.
*InformationApi* | [**getWebstoreInfo**](docs/Api/InformationApi.md#getwebstoreinfo) | **GET** /information | Gets the webstore and game server that the secret key belongs to.
*InformationApi* | [**setServerInformation**](docs/Api/InformationApi.md#setserverinformation) | **POST** /information | Sends information about the game server.
*ListingApi* | [**getListing**](docs/Api/ListingApi.md#getlisting) | **GET** /listing | Gets the categories and packages for the in-game store.
*PackagesApi* | [**getPackage**](docs/Api/PackagesApi.md#getpackage) | **GET** /package/{packageId} | Gets a package.
*PackagesApi* | [**getPackages**](docs/Api/PackagesApi.md#getpackages) | **GET** /packages | Gets all of the webstore&#39;s packages.
*PackagesApi* | [**updatePackage**](docs/Api/PackagesApi.md#updatepackage) | **PUT** /package/{packageId} | Updates a package&#39;s name, price or disabled state.
*PaymentsApi* | [**addPaymentNote**](docs/Api/PaymentsApi.md#addpaymentnote) | **POST** /payments/{transactionId}/note | Adds a note to a payment.
*PaymentsApi* | [**createPayment**](docs/Api/PaymentsApi.md#createpayment) | **POST** /payments | Creates a manual payment.
*PaymentsApi* | [**getPayment**](docs/Api/PaymentsApi.md#getpayment) | **GET** /payments/{transactionId} | Gets a payment by its transaction ID.
*PaymentsApi* | [**getPaymentFields**](docs/Api/PaymentsApi.md#getpaymentfields) | **GET** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package.
*PaymentsApi* | [**getPayments**](docs/Api/PaymentsApi.md#getpayments) | **GET** /payments | Gets the latest completed payments.
*PaymentsApi* | [**getPaymentsPaged**](docs/Api/PaymentsApi.md#getpaymentspaged) | **GET** /payments?paged&#x3D;1 | Gets all payments, 25 per page.
*PaymentsApi* | [**updatePayment**](docs/Api/PaymentsApi.md#updatepayment) | **PUT** /payments/{transactionId} | Updates a payment&#39;s username or status.
*PlatformApi* | [**getLatestPluginVersion**](docs/Api/PlatformApi.md#getlatestpluginversion) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform.
*PlatformApi* | [**ping**](docs/Api/PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable.
*PlayersApi* | [**getPlayerLookup**](docs/Api/PlayersApi.md#getplayerlookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans.
*PlayersApi* | [**getPlayerPackages**](docs/Api/PlayersApi.md#getplayerpackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns.
*QueueApi* | [**deleteCommands**](docs/Api/QueueApi.md#deletecommands) | **DELETE** /queue | Removes commands from the queue after they have run.
*QueueApi* | [**getDuePlayers**](docs/Api/QueueApi.md#getdueplayers) | **GET** /queue | Gets the players who have commands waiting to run.
*QueueApi* | [**getOfflineCommands**](docs/Api/QueueApi.md#getofflinecommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online.
*QueueApi* | [**getOnlineCommands**](docs/Api/QueueApi.md#getonlinecommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player.
*SalesApi* | [**getSales**](docs/Api/SalesApi.md#getsales) | **GET** /sales | Gets the webstore&#39;s active sales.

## Models

- [AccountInfo](docs/Model/AccountInfo.md)
- [Ban](docs/Model/Ban.md)
- [BanResponse](docs/Model/BanResponse.md)
- [BanUser](docs/Model/BanUser.md)
- [BansResponse](docs/Model/BansResponse.md)
- [CheckoutRequest](docs/Model/CheckoutRequest.md)
- [CheckoutUrl](docs/Model/CheckoutUrl.md)
- [CommandPlayer](docs/Model/CommandPlayer.md)
- [CommunityGoal](docs/Model/CommunityGoal.md)
- [Coupon](docs/Model/Coupon.md)
- [CouponDiscount](docs/Model/CouponDiscount.md)
- [CouponEffective](docs/Model/CouponEffective.md)
- [CouponExpire](docs/Model/CouponExpire.md)
- [CouponResponse](docs/Model/CouponResponse.md)
- [CouponsPage](docs/Model/CouponsPage.md)
- [CreateBanRequest](docs/Model/CreateBanRequest.md)
- [CreateCouponRequest](docs/Model/CreateCouponRequest.md)
- [CreateGiftCardRequest](docs/Model/CreateGiftCardRequest.md)
- [CreatePaymentRequest](docs/Model/CreatePaymentRequest.md)
- [CreatePaymentRequestPackagesInner](docs/Model/CreatePaymentRequestPackagesInner.md)
- [Currency](docs/Model/Currency.md)
- [DeleteCommandsRequest](docs/Model/DeleteCommandsRequest.md)
- [DuePlayer](docs/Model/DuePlayer.md)
- [DuePlayersResponse](docs/Model/DuePlayersResponse.md)
- [DuePlayersResponseMeta](docs/Model/DuePlayersResponseMeta.md)
- [Error](docs/Model/Error.md)
- [Event](docs/Model/Event.md)
- [GiftCard](docs/Model/GiftCard.md)
- [GiftCardBalance](docs/Model/GiftCardBalance.md)
- [GiftCardResponse](docs/Model/GiftCardResponse.md)
- [GiftCardsResponse](docs/Model/GiftCardsResponse.md)
- [GiftCardsResponseMeta](docs/Model/GiftCardsResponseMeta.md)
- [GiftCardsResponseMetaPagination](docs/Model/GiftCardsResponseMetaPagination.md)
- [LimitPeriod](docs/Model/LimitPeriod.md)
- [ListingCategory](docs/Model/ListingCategory.md)
- [ListingPackage](docs/Model/ListingPackage.md)
- [ListingPackageSale](docs/Model/ListingPackageSale.md)
- [ListingResponse](docs/Model/ListingResponse.md)
- [ListingSubcategory](docs/Model/ListingSubcategory.md)
- [OfflineCommand](docs/Model/OfflineCommand.md)
- [OfflineCommandConditions](docs/Model/OfflineCommandConditions.md)
- [OfflineCommandsResponse](docs/Model/OfflineCommandsResponse.md)
- [OfflineCommandsResponseMeta](docs/Model/OfflineCommandsResponseMeta.md)
- [OnlineCommand](docs/Model/OnlineCommand.md)
- [OnlineCommandConditions](docs/Model/OnlineCommandConditions.md)
- [OnlineCommandsResponse](docs/Model/OnlineCommandsResponse.md)
- [OnlineCommandsResponsePlayer](docs/Model/OnlineCommandsResponsePlayer.md)
- [Package](docs/Model/Package.md)
- [PackageCategory](docs/Model/PackageCategory.md)
- [Pagination](docs/Model/Pagination.md)
- [Payment](docs/Model/Payment.md)
- [PaymentField](docs/Model/PaymentField.md)
- [PaymentFieldUsernameValidation](docs/Model/PaymentFieldUsernameValidation.md)
- [PaymentGateway](docs/Model/PaymentGateway.md)
- [PaymentNoteRequest](docs/Model/PaymentNoteRequest.md)
- [PaymentNotesInner](docs/Model/PaymentNotesInner.md)
- [PaymentPackagesInner](docs/Model/PaymentPackagesInner.md)
- [PaymentPlayer](docs/Model/PaymentPlayer.md)
- [PaymentStatus](docs/Model/PaymentStatus.md)
- [PaymentsPage](docs/Model/PaymentsPage.md)
- [PlayerLookup](docs/Model/PlayerLookup.md)
- [PlayerLookupPaymentsInner](docs/Model/PlayerLookupPaymentsInner.md)
- [PlayerLookupPlayer](docs/Model/PlayerLookupPlayer.md)
- [PlayerPackage](docs/Model/PlayerPackage.md)
- [PlayerPackagePackage](docs/Model/PlayerPackagePackage.md)
- [PluginVersion](docs/Model/PluginVersion.md)
- [Sale](docs/Model/Sale.md)
- [SaleDiscount](docs/Model/SaleDiscount.md)
- [SaleEffective](docs/Model/SaleEffective.md)
- [SalesResponse](docs/Model/SalesResponse.md)
- [ServerInfo](docs/Model/ServerInfo.md)
- [TopUpGiftCardRequest](docs/Model/TopUpGiftCardRequest.md)
- [UpdatePackageRequest](docs/Model/UpdatePackageRequest.md)
- [UpdatePaymentRequest](docs/Model/UpdatePaymentRequest.md)
- [WebstoreInformation](docs/Model/WebstoreInformation.md)
- [WebstoreInformationAnalytics](docs/Model/WebstoreInformationAnalytics.md)
- [WebstoreInformationAnalyticsInternal](docs/Model/WebstoreInformationAnalyticsInternal.md)

## Authorization

Authentication schemes defined for the API:
### TebexSecret

- **Type**: API key
- **API key parameter name**: X-Tebex-Secret
- **Location**: HTTP header


## Tests

To run the tests, use:

```bash
composer install
vendor/bin/phpunit
```

## Author

tebex-integrations@overwolf.com

## About this package

This PHP package is automatically generated by the [OpenAPI Generator](https://openapi-generator.tech) project:

- API version: `1.0.0`
    - Generator version: `7.5.0`
- Build package: `org.openapitools.codegen.languages.PhpClientCodegen`
