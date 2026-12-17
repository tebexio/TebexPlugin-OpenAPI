# TebexPluginApi.SalesApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getSales**](SalesApi.md#getSales) | **GET** /sales | Gets the webstore&#39;s active sales.



## getSales

> SalesResponse getSales()

Gets the webstore&#39;s active sales.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.SalesApi();
apiInstance.getSales((error, data, response) => {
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

[**SalesResponse**](SalesResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

