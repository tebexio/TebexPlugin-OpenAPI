# TebexPlugin\EventsApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**sendEvents()**](EventsApi.md#sendEvents) | **POST** /events | Reports player events, such as joins. |


## `sendEvents()`

```php
sendEvents($event)
```

Reports player events, such as joins.

Send up to 1000 events at once. Only `server.join` events are stored; other event types are accepted and dropped.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\EventsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$event = array(new \TebexPlugin\Model\Event()); // \TebexPlugin\Model\Event[]

try {
    $apiInstance->sendEvents($event);
} catch (Exception $e) {
    echo 'Exception when calling EventsApi->sendEvents: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **event** | [**\TebexPlugin\Model\Event[]**](../Model/Event.md)|  | |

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
