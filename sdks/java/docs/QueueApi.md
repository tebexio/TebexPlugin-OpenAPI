# QueueApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteCommands**](QueueApi.md#deleteCommands) | **DELETE** /queue | Removes commands from the queue after they have run. |
| [**getDuePlayers**](QueueApi.md#getDuePlayers) | **GET** /queue | Gets the players who have commands waiting to run. |
| [**getOfflineCommands**](QueueApi.md#getOfflineCommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online. |
| [**getOnlineCommands**](QueueApi.md#getOnlineCommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player. |


<a id="deleteCommands"></a>
# **deleteCommands**
> deleteCommands(deleteCommandsRequest)

Removes commands from the queue after they have run.

Removes the given commands so they are not returned again.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.QueueApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    QueueApi apiInstance = new QueueApi(defaultClient);
    DeleteCommandsRequest deleteCommandsRequest = new DeleteCommandsRequest(); // DeleteCommandsRequest | 
    try {
      apiInstance.deleteCommands(deleteCommandsRequest);
    } catch (ApiException e) {
      System.err.println("Exception when calling QueueApi#deleteCommands");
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
| **deleteCommandsRequest** | [**DeleteCommandsRequest**](DeleteCommandsRequest.md)|  | |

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
| **204** | The commands were removed. |  -  |
| **400** | &#x60;ids&#x60; is missing, is not an array, or contains a value that is not a whole number. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="getDuePlayers"></a>
# **getDuePlayers**
> DuePlayersResponse getDuePlayers(from)

Gets the players who have commands waiting to run.

Returns each player that has at least one command that needs them to be online, and whether there are offline commands to run. Call it again after &#x60;meta.next_check&#x60; seconds.  Only commands queued in the last 9 months are included, unless &#x60;from&#x60; is given.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.QueueApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    QueueApi apiInstance = new QueueApi(defaultClient);
    String from = "2025-01-01"; // String | Only include commands queued on or after this date. Any date PHP can parse.
    try {
      DuePlayersResponse result = apiInstance.getDuePlayers(from);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling QueueApi#getDuePlayers");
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
| **from** | **String**| Only include commands queued on or after this date. Any date PHP can parse. | [optional] |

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

<a id="getOfflineCommands"></a>
# **getOfflineCommands**
> OfflineCommandsResponse getOfflineCommands()

Gets commands that can run without the player being online.

Returns up to 500 commands. &#x60;meta.limited&#x60; is true when more are waiting; delete the ones that ran and call this again.  &#x60;player.id&#x60; is Tebex&#39;s internal player ID (a string here). &#x60;player.uuid&#x60; is the player&#39;s platform ID (a Steam64 ID, an XUID, a Minecraft UUID without dashes, ...) and is what replaces &#x60;{id}&#x60; in a command. It is null for offline-mode Minecraft stores.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.QueueApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    QueueApi apiInstance = new QueueApi(defaultClient);
    try {
      OfflineCommandsResponse result = apiInstance.getOfflineCommands();
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling QueueApi#getOfflineCommands");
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

<a id="getOnlineCommands"></a>
# **getOnlineCommands**
> OnlineCommandsResponse getOnlineCommands(playerId)

Gets the commands waiting for an online player.

Run these commands only while the player is on the server. Commands that are not deleted with &#x60;DELETE /queue&#x60; are returned again.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.QueueApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    QueueApi apiInstance = new QueueApi(defaultClient);
    Long playerId = 1L; // Long | The player's `id` from `GET /queue`.
    try {
      OnlineCommandsResponse result = apiInstance.getOnlineCommands(playerId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling QueueApi#getOnlineCommands");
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
| **playerId** | **Long**| The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. | |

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

