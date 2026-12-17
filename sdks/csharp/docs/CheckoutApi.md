# TebexPlugin.TebexPlugin.CheckoutApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**CreateCheckoutUrl**](CheckoutApi.md#createcheckouturl) | **POST** /checkout | Creates a checkout link for a player. |

<a id="createcheckouturl"></a>
# **CreateCheckoutUrl**
> CheckoutUrl CreateCheckoutUrl (CheckoutRequest checkoutRequest)

Creates a checkout link for a player.

Creates a basket for the player with the package (or opens the category) and returns a link to it. Give `package_id` or `category_id`, and `username` or `username_id`.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class CreateCheckoutUrlExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CheckoutApi(config);
            var checkoutRequest = new CheckoutRequest(); // CheckoutRequest | 

            try
            {
                // Creates a checkout link for a player.
                CheckoutUrl result = apiInstance.CreateCheckoutUrl(checkoutRequest);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CheckoutApi.CreateCheckoutUrl: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the CreateCheckoutUrlWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Creates a checkout link for a player.
    ApiResponse<CheckoutUrl> response = apiInstance.CreateCheckoutUrlWithHttpInfo(checkoutRequest);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CheckoutApi.CreateCheckoutUrlWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **checkoutRequest** | [**CheckoutRequest**](CheckoutRequest.md) |  |  |

### Return type

[**CheckoutUrl**](CheckoutUrl.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | The checkout link. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

