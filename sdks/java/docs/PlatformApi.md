# PlatformApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getLatestPluginVersion**](PlatformApi.md#getLatestPluginVersion) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform. |
| [**ping**](PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable. |


<a id="getLatestPluginVersion"></a>
# **getLatestPluginVersion**
> PluginVersion getLatestPluginVersion(platform)

Gets the latest released plugin version for a platform.

Does not need a secret key. Returns &#x60;404&#x60; when the platform is unknown.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.models.*;
import TebexPlugin.PlatformApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");

    PlatformApi apiInstance = new PlatformApi(defaultClient);
    String platform = "bukkit"; // String | The plugin platform, for example `bukkit`.
    try {
      PluginVersion result = apiInstance.getLatestPluginVersion(platform);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PlatformApi#getLatestPluginVersion");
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
| **platform** | **String**| The plugin platform, for example &#x60;bukkit&#x60;. | |

### Return type

[**PluginVersion**](PluginVersion.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The latest version. |  -  |
| **404** | No version is published for this platform. |  -  |

<a id="ping"></a>
# **ping**
> String ping()

Checks that the API is reachable.

Returns the text &#x60;OK&#x60;. Does not need a secret key.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.models.*;
import TebexPlugin.PlatformApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");

    PlatformApi apiInstance = new PlatformApi(defaultClient);
    try {
      String result = apiInstance.ping();
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PlatformApi#ping");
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

**String**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: text/plain

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The API is reachable. |  -  |

