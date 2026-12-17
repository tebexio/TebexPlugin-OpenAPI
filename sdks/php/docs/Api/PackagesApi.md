# TebexPlugin\PackagesApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**getPackage()**](PackagesApi.md#getPackage) | **GET** /package/{packageId} | Gets a package. |
| [**getPackages()**](PackagesApi.md#getPackages) | **GET** /packages | Gets all of the webstore&#39;s packages. |
| [**updatePackage()**](PackagesApi.md#updatePackage) | **PUT** /package/{packageId} | Updates a package&#39;s name, price or disabled state. |


## `getPackage()`

```php
getPackage($package_id): \TebexPlugin\Model\Package
```

Gets a package.

An unknown package returns `400` (\"Unable to find a package with that ID\"), not `404`.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PackagesApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$package_id = 6276316; // int | The package ID.

try {
    $result = $apiInstance->getPackage($package_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PackagesApi->getPackage: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **package_id** | **int**| The package ID. | |

### Return type

[**\TebexPlugin\Model\Package**](../Model/Package.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPackages()`

```php
getPackages($verbose): \TebexPlugin\Model\Package[]
```

Gets all of the webstore's packages.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PackagesApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$verbose = True; // bool | When present (with any value), each package includes its `description`.

try {
    $result = $apiInstance->getPackages($verbose);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling PackagesApi->getPackages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **verbose** | **bool**| When present (with any value), each package includes its &#x60;description&#x60;. | [optional] |

### Return type

[**\TebexPlugin\Model\Package[]**](../Model/Package.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `updatePackage()`

```php
updatePackage($package_id, $update_package_request)
```

Updates a package's name, price or disabled state.

Only the fields that are sent are changed. A package locked by Tebex compliance cannot be enabled. The change is recorded in the store's security log.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\PackagesApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$package_id = 6276316; // int | The package ID.
$update_package_request = new \TebexPlugin\Model\UpdatePackageRequest(); // \TebexPlugin\Model\UpdatePackageRequest

try {
    $apiInstance->updatePackage($package_id, $update_package_request);
} catch (Exception $e) {
    echo 'Exception when calling PackagesApi->updatePackage: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **package_id** | **int**| The package ID. | |
| **update_package_request** | [**\TebexPlugin\Model\UpdatePackageRequest**](../Model/UpdatePackageRequest.md)|  | |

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
