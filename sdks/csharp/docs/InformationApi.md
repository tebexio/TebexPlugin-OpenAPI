# TebexPlugin.TebexPlugin.InformationApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**GetWebstoreInfo**](InformationApi.md#getwebstoreinfo) | **GET** /information | Gets the webstore and game server that the secret key belongs to. |
| [**SetServerInformation**](InformationApi.md#setserverinformation) | **POST** /information | Sends information about the game server. |

<a id="getwebstoreinfo"></a>
# **GetWebstoreInfo**
> WebstoreInformation GetWebstoreInfo ()

Gets the webstore and game server that the secret key belongs to.

Plugins should call this on startup to check the secret key. The first call also marks the game server as set up in the control panel.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetWebstoreInfoExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new InformationApi(config);

            try
            {
                // Gets the webstore and game server that the secret key belongs to.
                WebstoreInformation result = apiInstance.GetWebstoreInfo();
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling InformationApi.GetWebstoreInfo: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetWebstoreInfoWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the webstore and game server that the secret key belongs to.
    ApiResponse<WebstoreInformation> response = apiInstance.GetWebstoreInfoWithHttpInfo();
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling InformationApi.GetWebstoreInfoWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters
This endpoint does not need any parameter.
### Return type

[**WebstoreInformation**](WebstoreInformation.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The webstore and game server. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="setserverinformation"></a>
# **SetServerInformation**
> void SetServerInformation (Dictionary<string, Object>? requestBody = null)

Sends information about the game server.

Stores information about the game server, for server types that use it (such as Discord). The body is passed to the server type's handler; for other server types it is ignored.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class SetServerInformationExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new InformationApi(config);
            var requestBody = new Dictionary<string, Object>?(); // Dictionary<string, Object>? |  (optional) 

            try
            {
                // Sends information about the game server.
                apiInstance.SetServerInformation(requestBody);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling InformationApi.SetServerInformation: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the SetServerInformationWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Sends information about the game server.
    apiInstance.SetServerInformationWithHttpInfo(requestBody);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling InformationApi.SetServerInformationWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **requestBody** | [**Dictionary&lt;string, Object&gt;?**](Object.md) |  | [optional]  |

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
| **204** | Saved. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

