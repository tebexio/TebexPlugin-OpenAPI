# TebexPluginApi.PlatformApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getLatestPluginVersion**](PlatformApi.md#getLatestPluginVersion) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform.
[**ping**](PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable.



## getLatestPluginVersion

> PluginVersion getLatestPluginVersion(platform)

Gets the latest released plugin version for a platform.

Does not need a secret key. Returns &#x60;404&#x60; when the platform is unknown.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';

let apiInstance = new TebexPluginApi.PlatformApi();
let platform = "bukkit"; // String | The plugin platform, for example `bukkit`.
apiInstance.getLatestPluginVersion(platform, (error, data, response) => {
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
 **platform** | **String**| The plugin platform, for example &#x60;bukkit&#x60;. | 

### Return type

[**PluginVersion**](PluginVersion.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## ping

> String ping()

Checks that the API is reachable.

Returns the text &#x60;OK&#x60;. Does not need a secret key.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';

let apiInstance = new TebexPluginApi.PlatformApi();
apiInstance.ping((error, data, response) => {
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

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/plain

