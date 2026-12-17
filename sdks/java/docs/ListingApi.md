# ListingApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getListing**](ListingApi.md#getListing) | **GET** /listing | Gets the categories and packages for the in-game store. |


<a id="getListing"></a>
# **getListing**
> ListingResponse getListing()

Gets the categories and packages for the in-game store.

Returns the store&#39;s top-level categories with their subcategories and packages, with any active sale discounts applied. Restricted categories, disabled packages, unpublished packages and categories with no packages are left out. When the store filters packages by server, only this server&#39;s packages are included.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.ListingApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    ListingApi apiInstance = new ListingApi(defaultClient);
    try {
      ListingResponse result = apiInstance.getListing();
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling ListingApi#getListing");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters
This endpoint does not need any parameter.

### Return type

[**ListingResponse**](ListingResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The listing. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

