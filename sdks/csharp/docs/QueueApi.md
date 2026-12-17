# TebexPlugin.TebexPlugin.QueueApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**DeleteCommands**](QueueApi.md#deletecommands) | **DELETE** /queue | Removes commands from the queue after they have run. |
| [**GetDuePlayers**](QueueApi.md#getdueplayers) | **GET** /queue | Gets the players who have commands waiting to run. |
| [**GetOfflineCommands**](QueueApi.md#getofflinecommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online. |
| [**GetOnlineCommands**](QueueApi.md#getonlinecommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player. |

<a id="deletecommands"></a>
# **DeleteCommands**
> void DeleteCommands (DeleteCommandsRequest deleteCommandsRequest)

Removes commands from the queue after they have run.

Removes the given commands so they are not returned again.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class DeleteCommandsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new QueueApi(config);
            var deleteCommandsRequest = new DeleteCommandsRequest(); // DeleteCommandsRequest | 

            try
            {
                // Removes commands from the queue after they have run.
                apiInstance.DeleteCommands(deleteCommandsRequest);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling QueueApi.DeleteCommands: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the DeleteCommandsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Removes commands from the queue after they have run.
    apiInstance.DeleteCommandsWithHttpInfo(deleteCommandsRequest);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling QueueApi.DeleteCommandsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **deleteCommandsRequest** | [**DeleteCommandsRequest**](DeleteCommandsRequest.md) |  |  |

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
| **204** | The commands were removed. |  -  |
| **400** | &#x60;ids&#x60; is missing, is not an array, or contains a value that is not a whole number. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getdueplayers"></a>
# **GetDuePlayers**
> DuePlayersResponse GetDuePlayers (string? from = null)

Gets the players who have commands waiting to run.

Returns each player that has at least one command that needs them to be online, and whether there are offline commands to run. Call it again after `meta.next_check` seconds.  Only commands queued in the last 9 months are included, unless `from` is given.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetDuePlayersExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new QueueApi(config);
            var from = 2025-01-01;  // string? | Only include commands queued on or after this date. Any date PHP can parse. (optional) 

            try
            {
                // Gets the players who have commands waiting to run.
                DuePlayersResponse result = apiInstance.GetDuePlayers(from);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling QueueApi.GetDuePlayers: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetDuePlayersWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the players who have commands waiting to run.
    ApiResponse<DuePlayersResponse> response = apiInstance.GetDuePlayersWithHttpInfo(from);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling QueueApi.GetDuePlayersWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **from** | **string?** | Only include commands queued on or after this date. Any date PHP can parse. | [optional]  |

### Return type

[**DuePlayersResponse**](DuePlayersResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The players with commands waiting. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **422** | &#x60;from&#x60; is not a valid date. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getofflinecommands"></a>
# **GetOfflineCommands**
> OfflineCommandsResponse GetOfflineCommands ()

Gets commands that can run without the player being online.

Returns up to 500 commands. `meta.limited` is true when more are waiting; delete the ones that ran and call this again.  `player.id` is Tebex's internal player ID (a string here). `player.uuid` is the player's platform ID (a Steam64 ID, an XUID, a Minecraft UUID without dashes, ...) and is what replaces `{id}` in a command. It is null for offline-mode Minecraft stores.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetOfflineCommandsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new QueueApi(config);

            try
            {
                // Gets commands that can run without the player being online.
                OfflineCommandsResponse result = apiInstance.GetOfflineCommands();
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling QueueApi.GetOfflineCommands: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetOfflineCommandsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets commands that can run without the player being online.
    ApiResponse<OfflineCommandsResponse> response = apiInstance.GetOfflineCommandsWithHttpInfo();
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling QueueApi.GetOfflineCommandsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters
This endpoint does not need any parameter.
### Return type

[**OfflineCommandsResponse**](OfflineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The offline commands. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getonlinecommands"></a>
# **GetOnlineCommands**
> OnlineCommandsResponse GetOnlineCommands (long playerId)

Gets the commands waiting for an online player.

Run these commands only while the player is on the server. Commands that are not deleted with `DELETE /queue` are returned again.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetOnlineCommandsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new QueueApi(config);
            var playerId = 1;  // long | The player's `id` from `GET /queue`.

            try
            {
                // Gets the commands waiting for an online player.
                OnlineCommandsResponse result = apiInstance.GetOnlineCommands(playerId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling QueueApi.GetOnlineCommands: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetOnlineCommandsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the commands waiting for an online player.
    ApiResponse<OnlineCommandsResponse> response = apiInstance.GetOnlineCommandsWithHttpInfo(playerId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling QueueApi.GetOnlineCommandsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **playerId** | **long** | The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. |  |

### Return type

[**OnlineCommandsResponse**](OnlineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The player&#39;s commands. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

