# CouponsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createCoupon**](CouponsApi.md#createCoupon) | **POST** /coupons | Creates a coupon. |
| [**deleteCoupon**](CouponsApi.md#deleteCoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon. |
| [**deleteCouponByCode**](CouponsApi.md#deleteCouponByCode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code. |
| [**getCoupon**](CouponsApi.md#getCoupon) | **GET** /coupons/{couponId} | Gets a coupon. |
| [**getCoupons**](CouponsApi.md#getCoupons) | **GET** /coupons | Gets the webstore&#39;s coupons, 25 per page. |


<a id="createCoupon"></a>
# **createCoupon**
> CouponResponse createCoupon(createCouponRequest)

Creates a coupon.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CouponsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CouponsApi apiInstance = new CouponsApi(defaultClient);
    CreateCouponRequest createCouponRequest = new CreateCouponRequest(); // CreateCouponRequest | 
    try {
      CouponResponse result = apiInstance.createCoupon(createCouponRequest);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling CouponsApi#createCoupon");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **createCouponRequest** | [**CreateCouponRequest**](CreateCouponRequest.md)|  | |

### Return type

[**CouponResponse**](CouponResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The coupon that was created. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="deleteCoupon"></a>
# **deleteCoupon**
> deleteCoupon(couponId)

Deletes a coupon.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CouponsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CouponsApi apiInstance = new CouponsApi(defaultClient);
    Long couponId = 123L; // Long | The coupon ID.
    try {
      apiInstance.deleteCoupon(couponId);
    } catch (ApiException e) {
      System.err.println("Exception when calling CouponsApi#deleteCoupon");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **couponId** | **Long**| The coupon ID. | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **204** | The coupon was deleted. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |
| **422** | The change could not be made. |  -  |

<a id="deleteCouponByCode"></a>
# **deleteCouponByCode**
> deleteCouponByCode(code)

Deletes a coupon by its code.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CouponsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CouponsApi apiInstance = new CouponsApi(defaultClient);
    String code = "SUMMER10"; // String | The coupon code.
    try {
      apiInstance.deleteCouponByCode(code);
    } catch (ApiException e) {
      System.err.println("Exception when calling CouponsApi#deleteCouponByCode");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **code** | **String**| The coupon code. | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **204** | The coupon was deleted. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |
| **422** | The change could not be made. |  -  |

<a id="getCoupon"></a>
# **getCoupon**
> CouponResponse getCoupon(couponId)

Gets a coupon.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CouponsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CouponsApi apiInstance = new CouponsApi(defaultClient);
    Long couponId = 123L; // Long | The coupon ID.
    try {
      CouponResponse result = apiInstance.getCoupon(couponId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling CouponsApi#getCoupon");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **couponId** | **Long**| The coupon ID. | |

### Return type

[**CouponResponse**](CouponResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The coupon. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

<a id="getCoupons"></a>
# **getCoupons**
> CouponsPage getCoupons(page)

Gets the webstore&#39;s coupons, 25 per page.

Active coupons come first.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CouponsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CouponsApi apiInstance = new CouponsApi(defaultClient);
    Integer page = 1; // Integer | The page to return.
    try {
      CouponsPage result = apiInstance.getCoupons(page);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling CouponsApi#getCoupons");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **page** | **Integer**| The page to return. | [optional] [default to 1] |

### Return type

[**CouponsPage**](CouponsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | A page of coupons. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

