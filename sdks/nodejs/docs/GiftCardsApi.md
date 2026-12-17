# TebexPluginApi.GiftCardsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**createGiftCard**](GiftCardsApi.md#createGiftCard) | **POST** /gift-cards | Creates a gift card.
[**getGiftCard**](GiftCardsApi.md#getGiftCard) | **GET** /gift-cards/{giftCardId} | Gets a gift card.
[**getGiftCards**](GiftCardsApi.md#getGiftCards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards.
[**lookupGiftCard**](GiftCardsApi.md#lookupGiftCard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code.
[**topUpGiftCard**](GiftCardsApi.md#topUpGiftCard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card.
[**voidGiftCard**](GiftCardsApi.md#voidGiftCard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card.



## createGiftCard

> GiftCardResponse createGiftCard(createGiftCardRequest)

Creates a gift card.

The amount cannot be more than the store&#39;s maximum basket value.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.GiftCardsApi();
let createGiftCardRequest = new TebexPluginApi.CreateGiftCardRequest(); // CreateGiftCardRequest | 
apiInstance.createGiftCard(createGiftCardRequest, (error, data, response) => {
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
 **createGiftCardRequest** | [**CreateGiftCardRequest**](CreateGiftCardRequest.md)|  | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## getGiftCard

> GiftCardResponse getGiftCard(giftCardId)

Gets a gift card.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.GiftCardsApi();
let giftCardId = 123; // Number | The gift card ID.
apiInstance.getGiftCard(giftCardId, (error, data, response) => {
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
 **giftCardId** | **Number**| The gift card ID. | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getGiftCards

> GiftCardsResponse getGiftCards(opts)

Gets the webstore&#39;s gift cards.

Returns every gift card, newest first. With &#x60;paginated&#x3D;true&#x60; it returns 25 per page and adds &#x60;meta.pagination&#x60;.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.GiftCardsApi();
let opts = {
  'paginated': "paginated_example", // String | `true` to return 25 gift cards per page.
  'page': 1 // Number | The page to return when `paginated=true`.
};
apiInstance.getGiftCards(opts, (error, data, response) => {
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
 **paginated** | **String**| &#x60;true&#x60; to return 25 gift cards per page. | [optional] 
 **page** | **Number**| The page to return when &#x60;paginated&#x3D;true&#x60;. | [optional] [default to 1]

### Return type

[**GiftCardsResponse**](GiftCardsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## lookupGiftCard

> GiftCardResponse lookupGiftCard(code)

Gets a gift card by its code.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.GiftCardsApi();
let code = "0000123456789012"; // String | The gift card code.
apiInstance.lookupGiftCard(code, (error, data, response) => {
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
 **code** | **String**| The gift card code. | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## topUpGiftCard

> GiftCardResponse topUpGiftCard(giftCardId, topUpGiftCardRequest)

Adds balance to a gift card.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.GiftCardsApi();
let giftCardId = 123; // Number | The gift card ID.
let topUpGiftCardRequest = new TebexPluginApi.TopUpGiftCardRequest(); // TopUpGiftCardRequest | 
apiInstance.topUpGiftCard(giftCardId, topUpGiftCardRequest, (error, data, response) => {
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
 **giftCardId** | **Number**| The gift card ID. | 
 **topUpGiftCardRequest** | [**TopUpGiftCardRequest**](TopUpGiftCardRequest.md)|  | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## voidGiftCard

> GiftCardResponse voidGiftCard(giftCardId)

Voids a gift card.

The gift card is kept, with &#x60;void&#x60; set to true. Returns the gift card.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.GiftCardsApi();
let giftCardId = 123; // Number | The gift card ID.
apiInstance.voidGiftCard(giftCardId, (error, data, response) => {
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
 **giftCardId** | **Number**| The gift card ID. | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

