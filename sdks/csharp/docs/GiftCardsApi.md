# TebexPlugin.TebexPlugin.GiftCardsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**CreateGiftCard**](GiftCardsApi.md#creategiftcard) | **POST** /gift-cards | Creates a gift card. |
| [**GetGiftCard**](GiftCardsApi.md#getgiftcard) | **GET** /gift-cards/{giftCardId} | Gets a gift card. |
| [**GetGiftCards**](GiftCardsApi.md#getgiftcards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards. |
| [**LookupGiftCard**](GiftCardsApi.md#lookupgiftcard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code. |
| [**TopUpGiftCard**](GiftCardsApi.md#topupgiftcard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card. |
| [**VoidGiftCard**](GiftCardsApi.md#voidgiftcard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card. |

<a id="creategiftcard"></a>
# **CreateGiftCard**
> GiftCardResponse CreateGiftCard (CreateGiftCardRequest createGiftCardRequest)

Creates a gift card.

The amount cannot be more than the store's maximum basket value.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class CreateGiftCardExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new GiftCardsApi(config);
            var createGiftCardRequest = new CreateGiftCardRequest(); // CreateGiftCardRequest | 

            try
            {
                // Creates a gift card.
                GiftCardResponse result = apiInstance.CreateGiftCard(createGiftCardRequest);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling GiftCardsApi.CreateGiftCard: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the CreateGiftCardWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Creates a gift card.
    ApiResponse<GiftCardResponse> response = apiInstance.CreateGiftCardWithHttpInfo(createGiftCardRequest);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling GiftCardsApi.CreateGiftCardWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **createGiftCardRequest** | [**CreateGiftCardRequest**](CreateGiftCardRequest.md) |  |  |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card that was created. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getgiftcard"></a>
# **GetGiftCard**
> GiftCardResponse GetGiftCard (long giftCardId)

Gets a gift card.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetGiftCardExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new GiftCardsApi(config);
            var giftCardId = 123;  // long | The gift card ID.

            try
            {
                // Gets a gift card.
                GiftCardResponse result = apiInstance.GetGiftCard(giftCardId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling GiftCardsApi.GetGiftCard: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetGiftCardWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets a gift card.
    ApiResponse<GiftCardResponse> response = apiInstance.GetGiftCardWithHttpInfo(giftCardId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling GiftCardsApi.GetGiftCardWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **giftCardId** | **long** | The gift card ID. |  |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getgiftcards"></a>
# **GetGiftCards**
> GiftCardsResponse GetGiftCards (string? paginated = null, int? page = null)

Gets the webstore's gift cards.

Returns every gift card, newest first. With `paginated=true` it returns 25 per page and adds `meta.pagination`.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetGiftCardsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new GiftCardsApi(config);
            var paginated = "true";  // string? | `true` to return 25 gift cards per page. (optional) 
            var page = 1;  // int? | The page to return when `paginated=true`. (optional)  (default to 1)

            try
            {
                // Gets the webstore's gift cards.
                GiftCardsResponse result = apiInstance.GetGiftCards(paginated, page);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling GiftCardsApi.GetGiftCards: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetGiftCardsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the webstore's gift cards.
    ApiResponse<GiftCardsResponse> response = apiInstance.GetGiftCardsWithHttpInfo(paginated, page);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling GiftCardsApi.GetGiftCardsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **paginated** | **string?** | &#x60;true&#x60; to return 25 gift cards per page. | [optional]  |
| **page** | **int?** | The page to return when &#x60;paginated&#x3D;true&#x60;. | [optional] [default to 1] |

### Return type

[**GiftCardsResponse**](GiftCardsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift cards. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="lookupgiftcard"></a>
# **LookupGiftCard**
> GiftCardResponse LookupGiftCard (string code)

Gets a gift card by its code.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class LookupGiftCardExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new GiftCardsApi(config);
            var code = 0000123456789012;  // string | The gift card code.

            try
            {
                // Gets a gift card by its code.
                GiftCardResponse result = apiInstance.LookupGiftCard(code);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling GiftCardsApi.LookupGiftCard: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the LookupGiftCardWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets a gift card by its code.
    ApiResponse<GiftCardResponse> response = apiInstance.LookupGiftCardWithHttpInfo(code);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling GiftCardsApi.LookupGiftCardWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **code** | **string** | The gift card code. |  |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="topupgiftcard"></a>
# **TopUpGiftCard**
> GiftCardResponse TopUpGiftCard (long giftCardId, TopUpGiftCardRequest topUpGiftCardRequest)

Adds balance to a gift card.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class TopUpGiftCardExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new GiftCardsApi(config);
            var giftCardId = 123;  // long | The gift card ID.
            var topUpGiftCardRequest = new TopUpGiftCardRequest(); // TopUpGiftCardRequest | 

            try
            {
                // Adds balance to a gift card.
                GiftCardResponse result = apiInstance.TopUpGiftCard(giftCardId, topUpGiftCardRequest);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling GiftCardsApi.TopUpGiftCard: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the TopUpGiftCardWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Adds balance to a gift card.
    ApiResponse<GiftCardResponse> response = apiInstance.TopUpGiftCardWithHttpInfo(giftCardId, topUpGiftCardRequest);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling GiftCardsApi.TopUpGiftCardWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **giftCardId** | **long** | The gift card ID. |  |
| **topUpGiftCardRequest** | [**TopUpGiftCardRequest**](TopUpGiftCardRequest.md) |  |  |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card after the top-up. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |
| **422** | The change could not be made. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="voidgiftcard"></a>
# **VoidGiftCard**
> GiftCardResponse VoidGiftCard (long giftCardId)

Voids a gift card.

The gift card is kept, with `void` set to true. Returns the gift card.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class VoidGiftCardExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new GiftCardsApi(config);
            var giftCardId = 123;  // long | The gift card ID.

            try
            {
                // Voids a gift card.
                GiftCardResponse result = apiInstance.VoidGiftCard(giftCardId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling GiftCardsApi.VoidGiftCard: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the VoidGiftCardWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Voids a gift card.
    ApiResponse<GiftCardResponse> response = apiInstance.VoidGiftCardWithHttpInfo(giftCardId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling GiftCardsApi.VoidGiftCardWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **giftCardId** | **long** | The gift card ID. |  |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The voided gift card. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

