# TebexPluginApi.CouponsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**createCoupon**](CouponsApi.md#createCoupon) | **POST** /coupons | Creates a coupon.
[**deleteCoupon**](CouponsApi.md#deleteCoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon.
[**deleteCouponByCode**](CouponsApi.md#deleteCouponByCode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code.
[**getCoupon**](CouponsApi.md#getCoupon) | **GET** /coupons/{couponId} | Gets a coupon.
[**getCoupons**](CouponsApi.md#getCoupons) | **GET** /coupons | Gets the webstore&#39;s coupons, 25 per page.



## createCoupon

> CouponResponse createCoupon(createCouponRequest)

Creates a coupon.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CouponsApi();
let createCouponRequest = new TebexPluginApi.CreateCouponRequest(); // CreateCouponRequest | 
apiInstance.createCoupon(createCouponRequest, (error, data, response) => {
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
 **createCouponRequest** | [**CreateCouponRequest**](CreateCouponRequest.md)|  | 

### Return type

[**CouponResponse**](CouponResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## deleteCoupon

> deleteCoupon(couponId)

Deletes a coupon.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CouponsApi();
let couponId = 123; // Number | The coupon ID.
apiInstance.deleteCoupon(couponId, (error, data, response) => {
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
 **couponId** | **Number**| The coupon ID. | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## deleteCouponByCode

> deleteCouponByCode(code)

Deletes a coupon by its code.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CouponsApi();
let code = "SUMMER10"; // String | The coupon code.
apiInstance.deleteCouponByCode(code, (error, data, response) => {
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
 **code** | **String**| The coupon code. | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getCoupon

> CouponResponse getCoupon(couponId)

Gets a coupon.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CouponsApi();
let couponId = 123; // Number | The coupon ID.
apiInstance.getCoupon(couponId, (error, data, response) => {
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
 **couponId** | **Number**| The coupon ID. | 

### Return type

[**CouponResponse**](CouponResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getCoupons

> CouponsPage getCoupons(opts)

Gets the webstore&#39;s coupons, 25 per page.

Active coupons come first.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CouponsApi();
let opts = {
  'page': 1 // Number | The page to return.
};
apiInstance.getCoupons(opts, (error, data, response) => {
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

### Return type

[**CouponsPage**](CouponsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

