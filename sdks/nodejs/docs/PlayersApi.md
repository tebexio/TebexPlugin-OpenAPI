# TebexPluginApi.PlayersApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getPlayerLookup**](PlayersApi.md#getPlayerLookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans.
[**getPlayerPackages**](PlayersApi.md#getPlayerPackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns.



## getPlayerLookup

> PlayerLookup getPlayerLookup(player)

Looks up a player&#39;s purchase history and bans.

Accepts a platform ID or a username. Needs the webstore to be on the Plus plan; otherwise returns &#x60;400&#x60;.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PlayersApi();
let player = "76561198000000000"; // String | The player's platform ID or username.
apiInstance.getPlayerLookup(player, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **player** | **String**| The player&#39;s platform ID or username. | 

### Return type

[**PlayerLookup**](PlayerLookup.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getPlayerPackages

> [PlayerPackage] getPlayerPackages(playerId, opts)

Gets the packages a player owns.

Returns the packages from the player&#39;s completed payments, including packages gifted to them, that have not expired.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PlayersApi();
let playerId = "76561198000000000"; // String | The player's platform ID.
let opts = {
  '_package': "6276316,6276317" // String | Comma-separated package IDs. Only these packages are returned.
};
apiInstance.getPlayerPackages(playerId, opts, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **playerId** | **String**| The player&#39;s platform ID. | 
 **_package** | **String**| Comma-separated package IDs. Only these packages are returned. | [optional] 

### Return type

[**[PlayerPackage]**](PlayerPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

