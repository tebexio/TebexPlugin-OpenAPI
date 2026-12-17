# TebexPluginApi.PaymentsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**addPaymentNote**](PaymentsApi.md#addPaymentNote) | **POST** /payments/{transactionId}/note | Adds a note to a payment.
[**createPayment**](PaymentsApi.md#createPayment) | **POST** /payments | Creates a manual payment.
[**getPayment**](PaymentsApi.md#getPayment) | **GET** /payments/{transactionId} | Gets a payment by its transaction ID.
[**getPaymentFields**](PaymentsApi.md#getPaymentFields) | **GET** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package.
[**getPayments**](PaymentsApi.md#getPayments) | **GET** /payments | Gets the latest completed payments.
[**getPaymentsPaged**](PaymentsApi.md#getPaymentsPaged) | **GET** /payments?paged&#x3D;1 | Gets all payments, 25 per page.
[**updatePayment**](PaymentsApi.md#updatePayment) | **PUT** /payments/{transactionId} | Updates a payment&#39;s username or status.



## addPaymentNote

> addPaymentNote(transactionId, paymentNoteRequest)

Adds a note to a payment.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let transactionId = "tbx-26929122a56954-ab1d16"; // String | The payment's transaction ID.
let paymentNoteRequest = new TebexPluginApi.PaymentNoteRequest(); // PaymentNoteRequest | 
apiInstance.addPaymentNote(transactionId, paymentNoteRequest, (error, data, response) => {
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
 **transactionId** | **String**| The payment&#39;s transaction ID. | 
 **paymentNoteRequest** | [**PaymentNoteRequest**](PaymentNoteRequest.md)|  | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## createPayment

> createPayment(createPaymentRequest)

Creates a manual payment.

Creates a payment for a player, as if they had bought the packages. Identify the player with &#x60;username_id&#x60; or &#x60;ign&#x60;.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let createPaymentRequest = new TebexPluginApi.CreatePaymentRequest(); // CreatePaymentRequest | 
apiInstance.createPayment(createPaymentRequest, (error, data, response) => {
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
 **createPaymentRequest** | [**CreatePaymentRequest**](CreatePaymentRequest.md)|  | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## getPayment

> Payment getPayment(transactionId)

Gets a payment by its transaction ID.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let transactionId = "tbx-26929122a56954-ab1d16"; // String | The payment's transaction ID.
apiInstance.getPayment(transactionId, (error, data, response) => {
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
 **transactionId** | **String**| The payment&#39;s transaction ID. | 

### Return type

[**Payment**](Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getPaymentFields

> [PaymentField] getPaymentFields(packageId)

Gets the fields a player fills in when buying a package.

Returns the options a package asks for (custom price, server choice, Discord login, Epic ID and the package&#39;s variables). Returns an empty array when the package has none.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let packageId = 6276316; // Number | The package ID.
apiInstance.getPaymentFields(packageId, (error, data, response) => {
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
 **packageId** | **Number**| The package ID. | 

### Return type

[**[PaymentField]**](PaymentField.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getPayments

> [Payment] getPayments(opts)

Gets the latest completed payments.

Returns the most recent completed payments, newest first.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let opts = {
  'limit': 90 // Number | How many payments to return, from 1 to 100.
};
apiInstance.getPayments(opts, (error, data, response) => {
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
 **limit** | **Number**| How many payments to return, from 1 to 100. | [optional] [default to 90]

### Return type

[**[Payment]**](Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getPaymentsPaged

> PaymentsPage getPaymentsPaged(opts)

Gets all payments, 25 per page.

Returns payments of any status, newest first, as a page. With &#x60;simple&#x3D;true&#x60; the page leaves out the totals (&#x60;total&#x60;, &#x60;last_page&#x60;, &#x60;last_page_url&#x60;), which is faster on large stores.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let opts = {
  'page': 1, // Number | The page to return.
  'simple': "simple_example" // String | `true` to leave the totals out of the page.
};
apiInstance.getPaymentsPaged(opts, (error, data, response) => {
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
 **page** | **Number**| The page to return. | [optional] [default to 1]
 **simple** | **String**| &#x60;true&#x60; to leave the totals out of the page. | [optional] 

### Return type

[**PaymentsPage**](PaymentsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## updatePayment

> updatePayment(transactionId, updatePaymentRequest)

Updates a payment&#39;s username or status.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PaymentsApi();
let transactionId = "tbx-26929122a56954-ab1d16"; // String | The payment's transaction ID.
let updatePaymentRequest = new TebexPluginApi.UpdatePaymentRequest(); // UpdatePaymentRequest | 
apiInstance.updatePayment(transactionId, updatePaymentRequest, (error, data, response) => {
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
 **transactionId** | **String**| The payment&#39;s transaction ID. | 
 **updatePaymentRequest** | [**UpdatePaymentRequest**](UpdatePaymentRequest.md)|  | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

