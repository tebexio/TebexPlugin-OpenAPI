# AnalyticsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**sendStartupAnalytics**](AnalyticsApi.md#sendStartupAnalytics) | **POST** /analytics/startup | Reports that the plugin started. |


<a id="sendStartupAnalytics"></a>
# **sendStartupAnalytics**
> sendStartupAnalytics(requestBody)

Reports that the plugin started.

Accepts any body and stores nothing.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.AnalyticsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    AnalyticsApi apiInstance = new AnalyticsApi(defaultClient);
    Map<String, Object> requestBody = null; // Map<String, Object> | 
    try {
      apiInstance.sendStartupAnalytics(requestBody);
    } catch (ApiException e) {
      System.err.println("Exception when calling AnalyticsApi#sendStartupAnalytics");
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
| **requestBody** | [**Map&lt;String, Object&gt;**](Object.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Accepted. The body is empty. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

