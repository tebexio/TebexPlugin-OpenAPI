# TebexPlugin\QueueApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**deleteCommands()**](QueueApi.md#deleteCommands) | **DELETE** /queue | Removes commands from the queue after they have run. |
| [**getDuePlayers()**](QueueApi.md#getDuePlayers) | **GET** /queue | Gets the players who have commands waiting to run. |
| [**getOfflineCommands()**](QueueApi.md#getOfflineCommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online. |
| [**getOnlineCommands()**](QueueApi.md#getOnlineCommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player. |


## `deleteCommands()`

```php
deleteCommands($delete_commands_request)
```

Removes commands from the queue after they have run.

Removes the given commands so they are not returned again.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\QueueApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$delete_commands_request = new \TebexPlugin\Model\DeleteCommandsRequest(); // \TebexPlugin\Model\DeleteCommandsRequest

try {
    $apiInstance->deleteCommands($delete_commands_request);
} catch (Exception $e) {
    echo 'Exception when calling QueueApi->deleteCommands: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **delete_commands_request** | [**\TebexPlugin\Model\DeleteCommandsRequest**](../Model/DeleteCommandsRequest.md)|  | |

### Return type

void (empty response body)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getDuePlayers()`

```php
getDuePlayers($from): \TebexPlugin\Model\DuePlayersResponse
```

Gets the players who have commands waiting to run.

Returns each player that has at least one command that needs them to be online, and whether there are offline commands to run. Call it again after `meta.next_check` seconds.  Only commands queued in the last 9 months are included, unless `from` is given.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\QueueApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$from = 2025-01-01; // string | Only include commands queued on or after this date. Any date PHP can parse.

try {
    $result = $apiInstance->getDuePlayers($from);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling QueueApi->getDuePlayers: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **from** | **string**| Only include commands queued on or after this date. Any date PHP can parse. | [optional] |

### Return type

[**\TebexPlugin\Model\DuePlayersResponse**](../Model/DuePlayersResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getOfflineCommands()`

```php
getOfflineCommands(): \TebexPlugin\Model\OfflineCommandsResponse
```

Gets commands that can run without the player being online.

Returns up to 500 commands. `meta.limited` is true when more are waiting; delete the ones that ran and call this again.  `player.id` is Tebex's internal player ID (a string here). `player.uuid` is the player's platform ID (a Steam64 ID, an XUID, a Minecraft UUID without dashes, ...) and is what replaces `{id}` in a command. It is null for offline-mode Minecraft stores.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\QueueApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);

try {
    $result = $apiInstance->getOfflineCommands();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling QueueApi->getOfflineCommands: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexPlugin\Model\OfflineCommandsResponse**](../Model/OfflineCommandsResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getOnlineCommands()`

```php
getOnlineCommands($player_id): \TebexPlugin\Model\OnlineCommandsResponse
```

Gets the commands waiting for an online player.

Run these commands only while the player is on the server. Commands that are not deleted with `DELETE /queue` are returned again.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\QueueApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$player_id = 1; // int | The player's `id` from `GET /queue`.

try {
    $result = $apiInstance->getOnlineCommands($player_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling QueueApi->getOnlineCommands: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **player_id** | **int**| The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. | |

### Return type

[**\TebexPlugin\Model\OnlineCommandsResponse**](../Model/OnlineCommandsResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
