# TebexPlugin.TebexPlugin.EventsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**SendEvents**](EventsApi.md#sendevents) | **POST** /events | Reports player events, such as joins. |

<a id="sendevents"></a>
# **SendEvents**
> void SendEvents (List<Event> varEvent)

Reports player events, such as joins.

Send up to 1000 events at once. Only `server.join` events are stored; other event types are accepted and dropped.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class SendEventsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new EventsApi(config);
            var varEvent = new List<Event>(); // List<Event> | 

            try
            {
                // Reports player events, such as joins.
                apiInstance.SendEvents(varEvent);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling EventsApi.SendEvents: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the SendEventsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Reports player events, such as joins.
    apiInstance.SendEventsWithHttpInfo(varEvent);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling EventsApi.SendEventsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **varEvent** | [**List&lt;Event&gt;**](Event.md) |  |  |

### Return type

void (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **204** | The events were accepted. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

