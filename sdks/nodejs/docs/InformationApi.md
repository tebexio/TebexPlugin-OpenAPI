# TebexPluginApi.InformationApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getWebstoreInfo**](InformationApi.md#getWebstoreInfo) | **GET** /information | Gets the webstore and game server that the secret key belongs to.
[**setServerInformation**](InformationApi.md#setServerInformation) | **POST** /information | Sends information about the game server.



## getWebstoreInfo

> WebstoreInformation getWebstoreInfo()

Gets the webstore and game server that the secret key belongs to.

Plugins should call this on startup to check the secret key. The first call also marks the game server as set up in the control panel.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.InformationApi();
apiInstance.getWebstoreInfo((error, data, response) => {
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

[**WebstoreInformation**](WebstoreInformation.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## setServerInformation

> setServerInformation(opts)

Sends information about the game server.

Stores information about the game server, for server types that use it (such as Discord). The body is passed to the server type&#39;s handler; for other server types it is ignored.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.InformationApi();
let opts = {
  'requestBody': {key: null} // {String: Object} | 
};
apiInstance.setServerInformation(opts, (error, data, response) => {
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
 **requestBody** | [**{String: Object}**](Object.md)|  | [optional] 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

