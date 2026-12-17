# TebexPlugin.TebexPlugin.CommunityGoalsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**GetCommunityGoal**](CommunityGoalsApi.md#getcommunitygoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal. |
| [**GetCommunityGoals**](CommunityGoalsApi.md#getcommunitygoals) | **GET** /community_goals | Gets the webstore&#39;s community goals. |

<a id="getcommunitygoal"></a>
# **GetCommunityGoal**
> CommunityGoal GetCommunityGoal (long communityGoalId)

Gets a community goal.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetCommunityGoalExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CommunityGoalsApi(config);
            var communityGoalId = 123;  // long | The community goal ID.

            try
            {
                // Gets a community goal.
                CommunityGoal result = apiInstance.GetCommunityGoal(communityGoalId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CommunityGoalsApi.GetCommunityGoal: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetCommunityGoalWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets a community goal.
    ApiResponse<CommunityGoal> response = apiInstance.GetCommunityGoalWithHttpInfo(communityGoalId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CommunityGoalsApi.GetCommunityGoalWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **communityGoalId** | **long** | The community goal ID. |  |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getcommunitygoals"></a>
# **GetCommunityGoals**
> List&lt;CommunityGoal&gt; GetCommunityGoals ()

Gets the webstore's community goals.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetCommunityGoalsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new CommunityGoalsApi(config);

            try
            {
                // Gets the webstore's community goals.
                List<CommunityGoal> result = apiInstance.GetCommunityGoals();
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling CommunityGoalsApi.GetCommunityGoals: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetCommunityGoalsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the webstore's community goals.
    ApiResponse<List<CommunityGoal>> response = apiInstance.GetCommunityGoalsWithHttpInfo();
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling CommunityGoalsApi.GetCommunityGoalsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

