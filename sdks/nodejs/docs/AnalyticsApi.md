# TebexPluginApi.AnalyticsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**sendStartupAnalytics**](AnalyticsApi.md#sendStartupAnalytics) | **POST** /analytics/startup | Reports that the plugin started.



## sendStartupAnalytics

> sendStartupAnalytics(opts)

Reports that the plugin started.

Accepts any body and stores nothing.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.AnalyticsApi();
let opts = {
  'requestBody': {key: null} // {String: Object} | 
};
apiInstance.sendStartupAnalytics(opts, (error, data, response) => {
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

