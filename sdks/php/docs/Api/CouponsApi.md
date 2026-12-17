# TebexPlugin\CouponsApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**createCoupon()**](CouponsApi.md#createCoupon) | **POST** /coupons | Creates a coupon. |
| [**deleteCoupon()**](CouponsApi.md#deleteCoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon. |
| [**deleteCouponByCode()**](CouponsApi.md#deleteCouponByCode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code. |
| [**getCoupon()**](CouponsApi.md#getCoupon) | **GET** /coupons/{couponId} | Gets a coupon. |
| [**getCoupons()**](CouponsApi.md#getCoupons) | **GET** /coupons | Gets the webstore&#39;s coupons, 25 per page. |


## `createCoupon()`

```php
createCoupon($create_coupon_request): \TebexPlugin\Model\CouponResponse
```

Creates a coupon.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CouponsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$create_coupon_request = new \TebexPlugin\Model\CreateCouponRequest(); // \TebexPlugin\Model\CreateCouponRequest

try {
    $result = $apiInstance->createCoupon($create_coupon_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling CouponsApi->createCoupon: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **create_coupon_request** | [**\TebexPlugin\Model\CreateCouponRequest**](../Model/CreateCouponRequest.md)|  | |

### Return type

[**\TebexPlugin\Model\CouponResponse**](../Model/CouponResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `deleteCoupon()`

```php
deleteCoupon($coupon_id)
```

Deletes a coupon.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CouponsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$coupon_id = 123; // int | The coupon ID.

try {
    $apiInstance->deleteCoupon($coupon_id);
} catch (Exception $e) {
    echo 'Exception when calling CouponsApi->deleteCoupon: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **coupon_id** | **int**| The coupon ID. | |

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

## `deleteCouponByCode()`

```php
deleteCouponByCode($code)
```

Deletes a coupon by its code.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CouponsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$code = SUMMER10; // string | The coupon code.

try {
    $apiInstance->deleteCouponByCode($code);
} catch (Exception $e) {
    echo 'Exception when calling CouponsApi->deleteCouponByCode: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **code** | **string**| The coupon code. | |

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

## `getCoupon()`

```php
getCoupon($coupon_id): \TebexPlugin\Model\CouponResponse
```

Gets a coupon.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CouponsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$coupon_id = 123; // int | The coupon ID.

try {
    $result = $apiInstance->getCoupon($coupon_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling CouponsApi->getCoupon: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **coupon_id** | **int**| The coupon ID. | |

### Return type

[**\TebexPlugin\Model\CouponResponse**](../Model/CouponResponse.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCoupons()`

```php
getCoupons($page): \TebexPlugin\Model\CouponsPage
```

Gets the webstore's coupons, 25 per page.

Active coupons come first.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CouponsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$page = 1; // int | The page to return.

try {
    $result = $apiInstance->getCoupons($page);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling CouponsApi->getCoupons: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **page** | **int**| The page to return. | [optional] [default to 1] |

### Return type

[**\TebexPlugin\Model\CouponsPage**](../Model/CouponsPage.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
