# TebexPlugin.TebexPlugin.CouponsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**CreateCoupon**](CouponsApi.md#createcoupon) | **POST** /coupons | Creates a coupon. |
| [**DeleteCoupon**](CouponsApi.md#deletecoupon) | **DELETE** /coupons/{couponId} | Deletes a coupon. |
| [**DeleteCouponByCode**](CouponsApi.md#deletecouponbycode) | **DELETE** /coupons/{code}/code | Deletes a coupon by its code. |
| [**GetCoupon**](CouponsApi.md#getcoupon) | **GET** /coupons/{couponId} | Gets a coupon. |
| [**GetCoupons**](CouponsApi.md#getcoupons) | **GET** /coupons | Gets the webstore&#39;s coupons, 25 per page. |

<a id="createcoupon"></a>
# **CreateCoupon**
> CouponResponse CreateCoupon (CreateCouponRequest createCouponRequest)

Creates a coupon.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class CreateCouponExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CouponsApi(config);
            var createCouponRequest = new CreateCouponRequest(); // CreateCouponRequest | 

            try
            {
                // Creates a coupon.
                CouponResponse result = apiInstance.CreateCoupon(createCouponRequest);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CouponsApi.CreateCoupon: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the CreateCouponWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Creates a coupon.
    ApiResponse<CouponResponse> response = apiInstance.CreateCouponWithHttpInfo(createCouponRequest);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CouponsApi.CreateCouponWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **createCouponRequest** | [**CreateCouponRequest**](CreateCouponRequest.md) |  |  |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="deletecoupon"></a>
# **DeleteCoupon**
> void DeleteCoupon (long couponId)

Deletes a coupon.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class DeleteCouponExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CouponsApi(config);
            var couponId = 123;  // long | The coupon ID.

            try
            {
                // Deletes a coupon.
                apiInstance.DeleteCoupon(couponId);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CouponsApi.DeleteCoupon: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the DeleteCouponWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Deletes a coupon.
    apiInstance.DeleteCouponWithHttpInfo(couponId);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CouponsApi.DeleteCouponWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **couponId** | **long** | The coupon ID. |  |

### Return type

void (empty response body)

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="deletecouponbycode"></a>
# **DeleteCouponByCode**
> void DeleteCouponByCode (string code)

Deletes a coupon by its code.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class DeleteCouponByCodeExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CouponsApi(config);
            var code = SUMMER10;  // string | The coupon code.

            try
            {
                // Deletes a coupon by its code.
                apiInstance.DeleteCouponByCode(code);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CouponsApi.DeleteCouponByCode: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the DeleteCouponByCodeWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Deletes a coupon by its code.
    apiInstance.DeleteCouponByCodeWithHttpInfo(code);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CouponsApi.DeleteCouponByCodeWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **code** | **string** | The coupon code. |  |

### Return type

void (empty response body)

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getcoupon"></a>
# **GetCoupon**
> CouponResponse GetCoupon (long couponId)

Gets a coupon.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetCouponExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CouponsApi(config);
            var couponId = 123;  // long | The coupon ID.

            try
            {
                // Gets a coupon.
                CouponResponse result = apiInstance.GetCoupon(couponId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CouponsApi.GetCoupon: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetCouponWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets a coupon.
    ApiResponse<CouponResponse> response = apiInstance.GetCouponWithHttpInfo(couponId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CouponsApi.GetCouponWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **couponId** | **long** | The coupon ID. |  |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getcoupons"></a>
# **GetCoupons**
> CouponsPage GetCoupons (int? page = null)

Gets the webstore's coupons, 25 per page.

Active coupons come first.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetCouponsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CouponsApi(config);
            var page = 1;  // int? | The page to return. (optional)  (default to 1)

            try
            {
                // Gets the webstore's coupons, 25 per page.
                CouponsPage result = apiInstance.GetCoupons(page);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CouponsApi.GetCoupons: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetCouponsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the webstore's coupons, 25 per page.
    ApiResponse<CouponsPage> response = apiInstance.GetCouponsWithHttpInfo(page);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CouponsApi.GetCouponsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **page** | **int?** | The page to return. | [optional] [default to 1] |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

