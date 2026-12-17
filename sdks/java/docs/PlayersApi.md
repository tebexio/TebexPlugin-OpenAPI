# PlayersApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getPlayerLookup**](PlayersApi.md#getPlayerLookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans. |
| [**getPlayerPackages**](PlayersApi.md#getPlayerPackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns. |


<a id="getPlayerLookup"></a>
# **getPlayerLookup**
> PlayerLookup getPlayerLookup(player)

Looks up a player&#39;s purchase history and bans.

Accepts a platform ID or a username. Needs the webstore to be on the Plus plan; otherwise returns &#x60;400&#x60;.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PlayersApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PlayersApi apiInstance = new PlayersApi(defaultClient);
    String player = "76561198000000000"; // String | The player's platform ID or username.
    try {
      PlayerLookup result = apiInstance.getPlayerLookup(player);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PlayersApi#getPlayerLookup");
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
| **player** | **String**| The player&#39;s platform ID or username. | |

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

<a id="getPlayerPackages"></a>
# **getPlayerPackages**
> List&lt;PlayerPackage&gt; getPlayerPackages(playerId, _package)

Gets the packages a player owns.

Returns the packages from the player&#39;s completed payments, including packages gifted to them, that have not expired.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PlayersApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PlayersApi apiInstance = new PlayersApi(defaultClient);
    String playerId = "76561198000000000"; // String | The player's platform ID.
    String _package = "6276316,6276317"; // String | Comma-separated package IDs. Only these packages are returned.
    try {
      List<PlayerPackage> result = apiInstance.getPlayerPackages(playerId, _package);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PlayersApi#getPlayerPackages");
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
| **playerId** | **String**| The player&#39;s platform ID. | |
| **_package** | **String**| Comma-separated package IDs. Only these packages are returned. | [optional] |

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

