# TebexPlugin.TebexPlugin.PlayersApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**GetPlayerLookup**](PlayersApi.md#getplayerlookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans. |
| [**GetPlayerPackages**](PlayersApi.md#getplayerpackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns. |

<a id="getplayerlookup"></a>
# **GetPlayerLookup**
> PlayerLookup GetPlayerLookup (string player)

Looks up a player's purchase history and bans.

Accepts a platform ID or a username. Needs the webstore to be on the Plus plan; otherwise returns `400`.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetPlayerLookupExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PlayersApi(config);
            var player = 76561198000000000;  // string | The player's platform ID or username.

            try
            {
                // Looks up a player's purchase history and bans.
                PlayerLookup result = apiInstance.GetPlayerLookup(player);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PlayersApi.GetPlayerLookup: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetPlayerLookupWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Looks up a player's purchase history and bans.
    ApiResponse<PlayerLookup> response = apiInstance.GetPlayerLookupWithHttpInfo(player);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PlayersApi.GetPlayerLookupWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **player** | **string** | The player&#39;s platform ID or username. |  |

### Return type

[**PlayerLookup**](PlayerLookup.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The player&#39;s history. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getplayerpackages"></a>
# **GetPlayerPackages**
> List&lt;PlayerPackage&gt; GetPlayerPackages (string playerId, string? package = null)

Gets the packages a player owns.

Returns the packages from the player's completed payments, including packages gifted to them, that have not expired.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetPlayerPackagesExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PlayersApi(config);
            var playerId = 76561198000000000;  // string | The player's platform ID.
            var package = 6276316,6276317;  // string? | Comma-separated package IDs. Only these packages are returned. (optional) 

            try
            {
                // Gets the packages a player owns.
                List<PlayerPackage> result = apiInstance.GetPlayerPackages(playerId, package);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PlayersApi.GetPlayerPackages: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetPlayerPackagesWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the packages a player owns.
    ApiResponse<List<PlayerPackage>> response = apiInstance.GetPlayerPackagesWithHttpInfo(playerId, package);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PlayersApi.GetPlayerPackagesWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **playerId** | **string** | The player&#39;s platform ID. |  |
| **package** | **string?** | Comma-separated package IDs. Only these packages are returned. | [optional]  |

### Return type

[**List&lt;PlayerPackage&gt;**](PlayerPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The packages. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

