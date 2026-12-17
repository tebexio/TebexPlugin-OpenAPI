# CommunityGoalsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCommunityGoal**](CommunityGoalsApi.md#getCommunityGoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal. |
| [**getCommunityGoals**](CommunityGoalsApi.md#getCommunityGoals) | **GET** /community_goals | Gets the webstore&#39;s community goals. |


<a id="getCommunityGoal"></a>
# **getCommunityGoal**
> CommunityGoal getCommunityGoal(communityGoalId)

Gets a community goal.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CommunityGoalsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CommunityGoalsApi apiInstance = new CommunityGoalsApi(defaultClient);
    Long communityGoalId = 123L; // Long | The community goal ID.
    try {
      CommunityGoal result = apiInstance.getCommunityGoal(communityGoalId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling CommunityGoalsApi#getCommunityGoal");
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
| **communityGoalId** | **Long**| The community goal ID. | |

### Return type

[**CommunityGoal**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The community goal. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

<a id="getCommunityGoals"></a>
# **getCommunityGoals**
> List&lt;CommunityGoal&gt; getCommunityGoals()

Gets the webstore&#39;s community goals.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.CommunityGoalsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    CommunityGoalsApi apiInstance = new CommunityGoalsApi(defaultClient);
    try {
      List<CommunityGoal> result = apiInstance.getCommunityGoals();
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling CommunityGoalsApi#getCommunityGoals");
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

[**List&lt;CommunityGoal&gt;**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The community goals. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

