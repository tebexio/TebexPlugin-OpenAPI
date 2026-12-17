# TebexPluginApi.ListingApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getListing**](ListingApi.md#getListing) | **GET** /listing | Gets the categories and packages for the in-game store.



## getListing

> ListingResponse getListing()

Gets the categories and packages for the in-game store.

Returns the store&#39;s top-level categories with their subcategories and packages, with any active sale discounts applied. Restricted categories, disabled packages, unpublished packages and categories with no packages are left out. When the store filters packages by server, only this server&#39;s packages are included.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.ListingApi();
apiInstance.getListing((error, data, response) => {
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

[**ListingResponse**](ListingResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

