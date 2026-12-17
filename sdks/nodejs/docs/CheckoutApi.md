# TebexPluginApi.CheckoutApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**createCheckoutUrl**](CheckoutApi.md#createCheckoutUrl) | **POST** /checkout | Creates a checkout link for a player.



## createCheckoutUrl

> CheckoutUrl createCheckoutUrl(checkoutRequest)

Creates a checkout link for a player.

Creates a basket for the player with the package (or opens the category) and returns a link to it. Give &#x60;package_id&#x60; or &#x60;category_id&#x60;, and &#x60;username&#x60; or &#x60;username_id&#x60;.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CheckoutApi();
let checkoutRequest = new TebexPluginApi.CheckoutRequest(); // CheckoutRequest | 
apiInstance.createCheckoutUrl(checkoutRequest, (error, data, response) => {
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
 **checkoutRequest** | [**CheckoutRequest**](CheckoutRequest.md)|  | 

### Return type

[**CheckoutUrl**](CheckoutUrl.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

