# TebexPlugin\PlatformApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**getLatestPluginVersion()**](PlatformApi.md#getLatestPluginVersion) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform. |
| [**ping()**](PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable. |


## `getLatestPluginVersion()`

```php
getLatestPluginVersion($platform): \TebexPlugin\Model\PluginVersion
```

Gets the latest released plugin version for a platform.

Does not need a secret key. Returns `404` when the platform is unknown.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexPlugin\Api\PlatformApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$platform = bukkit; // string | The plugin platform, for example `bukkit`.

try {
    $result = $apiInstance->getLatestPluginVersion($platform);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PlatformApi->getLatestPluginVersion: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **platform** | **string**| The plugin platform, for example &#x60;bukkit&#x60;. | |

### Return type

[**\TebexPlugin\Model\PluginVersion**](../Model/PluginVersion.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `ping()`

```php
ping(): string
```

Checks that the API is reachable.

Returns the text `OK`. Does not need a secret key.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexPlugin\Api\PlatformApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->ping();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PlatformApi->ping: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

**string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `text/plain`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
