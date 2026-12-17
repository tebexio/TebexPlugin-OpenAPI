# TebexPlugin\GiftCardsApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**createGiftCard()**](GiftCardsApi.md#createGiftCard) | **POST** /gift-cards | Creates a gift card. |
| [**getGiftCard()**](GiftCardsApi.md#getGiftCard) | **GET** /gift-cards/{giftCardId} | Gets a gift card. |
| [**getGiftCards()**](GiftCardsApi.md#getGiftCards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards. |
| [**lookupGiftCard()**](GiftCardsApi.md#lookupGiftCard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code. |
| [**topUpGiftCard()**](GiftCardsApi.md#topUpGiftCard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card. |
| [**voidGiftCard()**](GiftCardsApi.md#voidGiftCard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card. |


## `createGiftCard()`

```php
createGiftCard($create_gift_card_request): \TebexPlugin\Model\GiftCardResponse
```

Creates a gift card.

The amount cannot be more than the store's maximum basket value.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\GiftCardsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$create_gift_card_request = new \TebexPlugin\Model\CreateGiftCardRequest(); // \TebexPlugin\Model\CreateGiftCardRequest

try {
    $result = $apiInstance->createGiftCard($create_gift_card_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling GiftCardsApi->createGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **create_gift_card_request** | [**\TebexPlugin\Model\CreateGiftCardRequest**](../Model/CreateGiftCardRequest.md)|  | |

### Return type

[**\TebexPlugin\Model\GiftCardResponse**](../Model/GiftCardResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getGiftCard()`

```php
getGiftCard($gift_card_id): \TebexPlugin\Model\GiftCardResponse
```

Gets a gift card.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\GiftCardsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$gift_card_id = 123; // int | The gift card ID.

try {
    $result = $apiInstance->getGiftCard($gift_card_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling GiftCardsApi->getGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **gift_card_id** | **int**| The gift card ID. | |

### Return type

[**\TebexPlugin\Model\GiftCardResponse**](../Model/GiftCardResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getGiftCards()`

```php
getGiftCards($paginated, $page): \TebexPlugin\Model\GiftCardsResponse
```

Gets the webstore's gift cards.

Returns every gift card, newest first. With `paginated=true` it returns 25 per page and adds `meta.pagination`.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\GiftCardsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$paginated = 'paginated_example'; // string | `true` to return 25 gift cards per page.
$page = 1; // int | The page to return when `paginated=true`.

try {
    $result = $apiInstance->getGiftCards($paginated, $page);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling GiftCardsApi->getGiftCards: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **paginated** | **string**| &#x60;true&#x60; to return 25 gift cards per page. | [optional] |
| **page** | **int**| The page to return when &#x60;paginated&#x3D;true&#x60;. | [optional] [default to 1] |

### Return type

[**\TebexPlugin\Model\GiftCardsResponse**](../Model/GiftCardsResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `lookupGiftCard()`

```php
lookupGiftCard($code): \TebexPlugin\Model\GiftCardResponse
```

Gets a gift card by its code.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\GiftCardsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$code = 0000123456789012; // string | The gift card code.

try {
    $result = $apiInstance->lookupGiftCard($code);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling GiftCardsApi->lookupGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **code** | **string**| The gift card code. | |

### Return type

[**\TebexPlugin\Model\GiftCardResponse**](../Model/GiftCardResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `topUpGiftCard()`

```php
topUpGiftCard($gift_card_id, $top_up_gift_card_request): \TebexPlugin\Model\GiftCardResponse
```

Adds balance to a gift card.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\GiftCardsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$gift_card_id = 123; // int | The gift card ID.
$top_up_gift_card_request = new \TebexPlugin\Model\TopUpGiftCardRequest(); // \TebexPlugin\Model\TopUpGiftCardRequest

try {
    $result = $apiInstance->topUpGiftCard($gift_card_id, $top_up_gift_card_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling GiftCardsApi->topUpGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **gift_card_id** | **int**| The gift card ID. | |
| **top_up_gift_card_request** | [**\TebexPlugin\Model\TopUpGiftCardRequest**](../Model/TopUpGiftCardRequest.md)|  | |

### Return type

[**\TebexPlugin\Model\GiftCardResponse**](../Model/GiftCardResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `voidGiftCard()`

```php
voidGiftCard($gift_card_id): \TebexPlugin\Model\GiftCardResponse
```

Voids a gift card.

The gift card is kept, with `void` set to true. Returns the gift card.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\GiftCardsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$gift_card_id = 123; // int | The gift card ID.

try {
    $result = $apiInstance->voidGiftCard($gift_card_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling GiftCardsApi->voidGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **gift_card_id** | **int**| The gift card ID. | |

### Return type

[**\TebexPlugin\Model\GiftCardResponse**](../Model/GiftCardResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
