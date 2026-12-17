# CouponsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createCoupon**](CouponsApi.md#createCoupon) | **POST** /coupons | Creates a coupon. |
| [**deleteCoupon**](CouponsApi.md#deleteCoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon. |
| [**deleteCouponByCode**](CouponsApi.md#deleteCouponByCode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code. |
| [**getCoupon**](CouponsApi.md#getCoupon) | **GET** /coupons/{couponId} | Gets a coupon. |
| [**getCoupons**](CouponsApi.md#getCoupons) | **GET** /coupons | Gets the webstore&#39;s coupons, 25 per page. |


<a name="createCoupon"></a>
# **createCoupon**
> CouponResponse createCoupon(CreateCouponRequest)

Creates a coupon.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **CreateCouponRequest** | [**CreateCouponRequest**](../Models/CreateCouponRequest.md)|  | |

### Return type

[**CouponResponse**](../Models/CouponResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="deleteCoupon"></a>
# **deleteCoupon**
> deleteCoupon(couponId)

Deletes a coupon.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **couponId** | **Long**| The coupon ID. | [default to null] |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="deleteCouponByCode"></a>
# **deleteCouponByCode**
> deleteCouponByCode(code)

Deletes a coupon by its code.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **code** | **String**| The coupon code. | [default to null] |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCoupon"></a>
# **getCoupon**
> CouponResponse getCoupon(couponId)

Gets a coupon.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **couponId** | **Long**| The coupon ID. | [default to null] |

### Return type

[**CouponResponse**](../Models/CouponResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCoupons"></a>
# **getCoupons**
> CouponsPage getCoupons(page)

Gets the webstore&#39;s coupons, 25 per page.

    Active coupons come first.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **page** | **Integer**| The page to return. | [optional] [default to 1] |

### Return type

[**CouponsPage**](../Models/CouponsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

