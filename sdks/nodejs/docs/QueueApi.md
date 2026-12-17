# TebexPluginApi.QueueApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**deleteCommands**](QueueApi.md#deleteCommands) | **DELETE** /queue | Removes commands from the queue after they have run.
[**getDuePlayers**](QueueApi.md#getDuePlayers) | **GET** /queue | Gets the players who have commands waiting to run.
[**getOfflineCommands**](QueueApi.md#getOfflineCommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online.
[**getOnlineCommands**](QueueApi.md#getOnlineCommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player.



## deleteCommands

> deleteCommands(deleteCommandsRequest)

Removes commands from the queue after they have run.

Removes the given commands so they are not returned again.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.QueueApi();
let deleteCommandsRequest = new TebexPluginApi.DeleteCommandsRequest(); // DeleteCommandsRequest | 
apiInstance.deleteCommands(deleteCommandsRequest, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully.');
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteCommandsRequest** | [**DeleteCommandsRequest**](DeleteCommandsRequest.md)|  | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## getDuePlayers

> DuePlayersResponse getDuePlayers(opts)

Gets the players who have commands waiting to run.

Returns each player that has at least one command that needs them to be online, and whether there are offline commands to run. Call it again after &#x60;meta.next_check&#x60; seconds.  Only commands queued in the last 9 months are included, unless &#x60;from&#x60; is given.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.QueueApi();
let opts = {
  'from': "2025-01-01" // String | Only include commands queued on or after this date. Any date PHP can parse.
};
apiInstance.getDuePlayers(opts, (error, data, response) => {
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
 **from** | **String**| Only include commands queued on or after this date. Any date PHP can parse. | [optional] 

### Return type

[**DuePlayersResponse**](DuePlayersResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getOfflineCommands

> OfflineCommandsResponse getOfflineCommands()

Gets commands that can run without the player being online.

Returns up to 500 commands. &#x60;meta.limited&#x60; is true when more are waiting; delete the ones that ran and call this again.  &#x60;player.id&#x60; is Tebex&#39;s internal player ID (a string here). &#x60;player.uuid&#x60; is the player&#39;s platform ID (a Steam64 ID, an XUID, a Minecraft UUID without dashes, ...) and is what replaces &#x60;{id}&#x60; in a command. It is null for offline-mode Minecraft stores.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.QueueApi();
apiInstance.getOfflineCommands((error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**OfflineCommandsResponse**](OfflineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getOnlineCommands

> OnlineCommandsResponse getOnlineCommands(playerId)

Gets the commands waiting for an online player.

Run these commands only while the player is on the server. Commands that are not deleted with &#x60;DELETE /queue&#x60; are returned again.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.QueueApi();
let playerId = 1; // Number | The player's `id` from `GET /queue`.
apiInstance.getOnlineCommands(playerId, (error, data, response) => {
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
 **playerId** | **Number**| The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. | 

### Return type

[**OnlineCommandsResponse**](OnlineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

