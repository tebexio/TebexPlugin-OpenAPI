# TebexPlugin\PaymentsApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**addPaymentNote()**](PaymentsApi.md#addPaymentNote) | **POST** /payments/{transactionId}/note | Adds a note to a payment. |
| [**createPayment()**](PaymentsApi.md#createPayment) | **POST** /payments | Creates a manual payment. |
| [**getPayment()**](PaymentsApi.md#getPayment) | **GET** /payments/{transactionId} | Gets a payment by its transaction ID. |
| [**getPaymentFields()**](PaymentsApi.md#getPaymentFields) | **GET** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package. |
| [**getPayments()**](PaymentsApi.md#getPayments) | **GET** /payments | Gets the latest completed payments. |
| [**getPaymentsPaged()**](PaymentsApi.md#getPaymentsPaged) | **GET** /payments?paged&#x3D;1 | Gets all payments, 25 per page. |
| [**updatePayment()**](PaymentsApi.md#updatePayment) | **PUT** /payments/{transactionId} | Updates a payment&#39;s username or status. |


## `addPaymentNote()`

```php
addPaymentNote($transaction_id, $payment_note_request)
```

Adds a note to a payment.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$transaction_id = tbx-26929122a56954-ab1d16; // string | The payment's transaction ID.
$payment_note_request = new \TebexPlugin\Model\PaymentNoteRequest(); // \TebexPlugin\Model\PaymentNoteRequest

try {
    $apiInstance->addPaymentNote($transaction_id, $payment_note_request);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->addPaymentNote: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **transaction_id** | **string**| The payment&#39;s transaction ID. | |
| **payment_note_request** | [**\TebexPlugin\Model\PaymentNoteRequest**](../Model/PaymentNoteRequest.md)|  | |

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

## `createPayment()`

```php
createPayment($create_payment_request)
```

Creates a manual payment.

Creates a payment for a player, as if they had bought the packages. Identify the player with `username_id` or `ign`.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$create_payment_request = new \TebexPlugin\Model\CreatePaymentRequest(); // \TebexPlugin\Model\CreatePaymentRequest

try {
    $apiInstance->createPayment($create_payment_request);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->createPayment: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **create_payment_request** | [**\TebexPlugin\Model\CreatePaymentRequest**](../Model/CreatePaymentRequest.md)|  | |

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

## `getPayment()`

```php
getPayment($transaction_id): \TebexPlugin\Model\Payment
```

Gets a payment by its transaction ID.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$transaction_id = tbx-26929122a56954-ab1d16; // string | The payment's transaction ID.

try {
    $result = $apiInstance->getPayment($transaction_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->getPayment: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **transaction_id** | **string**| The payment&#39;s transaction ID. | |

### Return type

[**\TebexPlugin\Model\Payment**](../Model/Payment.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPaymentFields()`

```php
getPaymentFields($package_id): \TebexPlugin\Model\PaymentField[]
```

Gets the fields a player fills in when buying a package.

Returns the options a package asks for (custom price, server choice, Discord login, Epic ID and the package's variables). Returns an empty array when the package has none.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$package_id = 6276316; // int | The package ID.

try {
    $result = $apiInstance->getPaymentFields($package_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->getPaymentFields: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **package_id** | **int**| The package ID. | |

### Return type

[**\TebexPlugin\Model\PaymentField[]**](../Model/PaymentField.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPayments()`

```php
getPayments($limit): \TebexPlugin\Model\Payment[]
```

Gets the latest completed payments.

Returns the most recent completed payments, newest first.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$limit = 90; // int | How many payments to return, from 1 to 100.

try {
    $result = $apiInstance->getPayments($limit);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->getPayments: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **limit** | **int**| How many payments to return, from 1 to 100. | [optional] [default to 90] |

### Return type

[**\TebexPlugin\Model\Payment[]**](../Model/Payment.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPaymentsPaged()`

```php
getPaymentsPaged($page, $simple): \TebexPlugin\Model\PaymentsPage
```

Gets all payments, 25 per page.

Returns payments of any status, newest first, as a page. With `simple=true` the page leaves out the totals (`total`, `last_page`, `last_page_url`), which is faster on large stores.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$page = 1; // int | The page to return.
$simple = 'simple_example'; // string | `true` to leave the totals out of the page.

try {
    $result = $apiInstance->getPaymentsPaged($page, $simple);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->getPaymentsPaged: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **page** | **int**| The page to return. | [optional] [default to 1] |
| **simple** | **string**| &#x60;true&#x60; to leave the totals out of the page. | [optional] |

### Return type

[**\TebexPlugin\Model\PaymentsPage**](../Model/PaymentsPage.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `updatePayment()`

```php
updatePayment($transaction_id, $update_payment_request)
```

Updates a payment's username or status.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PaymentsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$transaction_id = tbx-26929122a56954-ab1d16; // string | The payment's transaction ID.
$update_payment_request = new \TebexPlugin\Model\UpdatePaymentRequest(); // \TebexPlugin\Model\UpdatePaymentRequest

try {
    $apiInstance->updatePayment($transaction_id, $update_payment_request);
} catch (Exception $e) {
    echo 'Exception when calling PaymentsApi->updatePayment: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **transaction_id** | **string**| The payment&#39;s transaction ID. | |
| **update_payment_request** | [**\TebexPlugin\Model\UpdatePaymentRequest**](../Model/UpdatePaymentRequest.md)|  | |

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
