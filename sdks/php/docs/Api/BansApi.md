# TebexPlugin\BansApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**createBan()**](BansApi.md#createBan) | **POST** /bans | Bans a player or IP address from the webstore. |
| [**deleteBan()**](BansApi.md#deleteBan) | **DELETE** /bans/{player} | Removes a player&#39;s ban. |
| [**getBans()**](BansApi.md#getBans) | **GET** /bans | Gets the webstore&#39;s bans. |


## `createBan()`

```php
createBan($create_ban_request): \TebexPlugin\Model\BanResponse
```

Bans a player or IP address from the webstore.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\BansApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$create_ban_request = new \TebexPlugin\Model\CreateBanRequest(); // \TebexPlugin\Model\CreateBanRequest

try {
    $result = $apiInstance->createBan($create_ban_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling BansApi->createBan: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **create_ban_request** | [**\TebexPlugin\Model\CreateBanRequest**](../Model/CreateBanRequest.md)|  | |

### Return type

[**\TebexPlugin\Model\BanResponse**](../Model/BanResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `deleteBan()`

```php
deleteBan($player)
```

Removes a player's ban.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\BansApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$player = TebexDev; // string | The banned player's platform ID or username.

try {
    $apiInstance->deleteBan($player);
} catch (Exception $e) {
    echo 'Exception when calling BansApi->deleteBan: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **player** | **string**| The banned player&#39;s platform ID or username. | |

### Return type

void (empty response body)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getBans()`

```php
getBans(): \TebexPlugin\Model\BansResponse
```

Gets the webstore's bans.

Returns the first 25 bans only; there is no way to request later pages.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\BansApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);

try {
    $result = $apiInstance->getBans();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling BansApi->getBans: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexPlugin\Model\BansResponse**](../Model/BansResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
