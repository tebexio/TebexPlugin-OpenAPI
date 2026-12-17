# TebexPlugin\SalesApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**getSales()**](SalesApi.md#getSales) | **GET** /sales | Gets the webstore&#39;s active sales. |


## `getSales()`

```php
getSales(): \TebexPlugin\Model\SalesResponse
```

Gets the webstore's active sales.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\SalesApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);

try {
    $result = $apiInstance->getSales();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling SalesApi->getSales: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexPlugin\Model\SalesResponse**](../Model/SalesResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
