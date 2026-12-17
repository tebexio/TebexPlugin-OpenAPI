# TebexPlugin\CommunityGoalsApi

All URIs are relative to https://plugin.tebex.io, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**getCommunityGoal()**](CommunityGoalsApi.md#getCommunityGoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal. |
| [**getCommunityGoals()**](CommunityGoalsApi.md#getCommunityGoals) | **GET** /community_goals | Gets the webstore&#39;s community goals. |


## `getCommunityGoal()`

```php
getCommunityGoal($community_goal_id): \TebexPlugin\Model\CommunityGoal
```

Gets a community goal.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CommunityGoalsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$community_goal_id = 123; // int | The community goal ID.

try {
    $result = $apiInstance->getCommunityGoal($community_goal_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling CommunityGoalsApi->getCommunityGoal: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **community_goal_id** | **int**| The community goal ID. | |

### Return type

[**\TebexPlugin\Model\CommunityGoal**](../Model/CommunityGoal.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCommunityGoals()`

```php
getCommunityGoals(): \TebexPlugin\Model\CommunityGoal[]
```

Gets the webstore's community goals.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure API key authorization: TebexSecret
$config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKey('X-Tebex-Secret', 'YOUR_API_KEY');
// Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
// $config = TebexPlugin\Configuration::getDefaultConfiguration()->setApiKeyPrefix('X-Tebex-Secret', 'Bearer');


$apiInstance = new TebexPlugin\Api\CommunityGoalsApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);

try {
    $result = $apiInstance->getCommunityGoals();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling CommunityGoalsApi->getCommunityGoals: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexPlugin\Model\CommunityGoal[]**](../Model/CommunityGoal.md)

### Authorization

[TebexSecret](../../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
