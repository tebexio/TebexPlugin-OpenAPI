# TebexPlugin\CheckoutApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**createCheckoutUrl()**](CheckoutApi.md#createCheckoutUrl) | **POST** /checkout | Creates a checkout link for a player. |


## `createCheckoutUrl()`

```php
createCheckoutUrl($checkout_request): \TebexPlugin\Model\CheckoutUrl
```

Creates a checkout link for a player.

Creates a basket for the player with the package (or opens the category) and returns a link to it. Give `package_id` or `category_id`, and `username` or `username_id`.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CheckoutApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$checkout_request = new \TebexPlugin\Model\CheckoutRequest(); // \TebexPlugin\Model\CheckoutRequest

try {
    $result = $apiInstance->createCheckoutUrl($checkout_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling CheckoutApi->createCheckoutUrl: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **checkout_request** | [**\TebexPlugin\Model\CheckoutRequest**](../Model/CheckoutRequest.md)|  | |

### Return type

[**\TebexPlugin\Model\CheckoutUrl**](../Model/CheckoutUrl.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
