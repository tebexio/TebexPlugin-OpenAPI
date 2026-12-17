# TebexPlugin\PlayersApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**getPlayerLookup()**](PlayersApi.md#getPlayerLookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans. |
| [**getPlayerPackages()**](PlayersApi.md#getPlayerPackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns. |


## `getPlayerLookup()`

```php
getPlayerLookup($player): \TebexPlugin\Model\PlayerLookup
```

Looks up a player's purchase history and bans.

Accepts a platform ID or a username. Needs the webstore to be on the Plus plan; otherwise returns `400`.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PlayersApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$player = 76561198000000000; // string | The player's platform ID or username.

try {
    $result = $apiInstance->getPlayerLookup($player);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PlayersApi->getPlayerLookup: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **player** | **string**| The player&#39;s platform ID or username. | |

### Return type

[**\TebexPlugin\Model\PlayerLookup**](../Model/PlayerLookup.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPlayerPackages()`

```php
getPlayerPackages($player_id, $package): \TebexPlugin\Model\PlayerPackage[]
```

Gets the packages a player owns.

Returns the packages from the player's completed payments, including packages gifted to them, that have not expired.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PlayersApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$player_id = 76561198000000000; // string | The player's platform ID.
$package = 6276316,6276317; // string | Comma-separated package IDs. Only these packages are returned.

try {
    $result = $apiInstance->getPlayerPackages($player_id, $package);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PlayersApi->getPlayerPackages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **player_id** | **string**| The player&#39;s platform ID. | |
| **package** | **string**| Comma-separated package IDs. Only these packages are returned. | [optional] |

### Return type

[**\TebexPlugin\Model\PlayerPackage[]**](../Model/PlayerPackage.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
