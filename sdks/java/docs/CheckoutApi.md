# CheckoutApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createCheckoutUrl**](CheckoutApi.md#createCheckoutUrl) | **POST** /checkout | Creates a checkout link for a player. |


<a id="createCheckoutUrl"></a>
# **createCheckoutUrl**
> CheckoutUrl createCheckoutUrl(checkoutRequest)

Creates a checkout link for a player.

Creates a basket for the player with the package (or opens the category) and returns a link to it. Give &#x60;package_id&#x60; or &#x60;category_id&#x60;, and &#x60;username&#x60; or &#x60;username_id&#x60;.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CheckoutApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CheckoutApi apiInstance = new CheckoutApi(defaultClient);
    CheckoutRequest checkoutRequest = new CheckoutRequest(); // CheckoutRequest | 
    try {
      CheckoutUrl result = apiInstance.createCheckoutUrl(checkoutRequest);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling CheckoutApi#createCheckoutUrl");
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
| **checkoutRequest** | [**CheckoutRequest**](CheckoutRequest.md)|  | |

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

