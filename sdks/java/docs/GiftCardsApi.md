# GiftCardsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createGiftCard**](GiftCardsApi.md#createGiftCard) | **POST** /gift-cards | Creates a gift card. |
| [**getGiftCard**](GiftCardsApi.md#getGiftCard) | **GET** /gift-cards/{giftCardId} | Gets a gift card. |
| [**getGiftCards**](GiftCardsApi.md#getGiftCards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards. |
| [**lookupGiftCard**](GiftCardsApi.md#lookupGiftCard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code. |
| [**topUpGiftCard**](GiftCardsApi.md#topUpGiftCard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card. |
| [**voidGiftCard**](GiftCardsApi.md#voidGiftCard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card. |


<a id="createGiftCard"></a>
# **createGiftCard**
> GiftCardResponse createGiftCard(createGiftCardRequest)

Creates a gift card.

The amount cannot be more than the store&#39;s maximum basket value.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.GiftCardsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    GiftCardsApi apiInstance = new GiftCardsApi(defaultClient);
    CreateGiftCardRequest createGiftCardRequest = new CreateGiftCardRequest(); // CreateGiftCardRequest | 
    try {
      GiftCardResponse result = apiInstance.createGiftCard(createGiftCardRequest);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling GiftCardsApi#createGiftCard");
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
| **createGiftCardRequest** | [**CreateGiftCardRequest**](CreateGiftCardRequest.md)|  | |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card that was created. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="getGiftCard"></a>
# **getGiftCard**
> GiftCardResponse getGiftCard(giftCardId)

Gets a gift card.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.GiftCardsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    GiftCardsApi apiInstance = new GiftCardsApi(defaultClient);
    Long giftCardId = 123L; // Long | The gift card ID.
    try {
      GiftCardResponse result = apiInstance.getGiftCard(giftCardId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling GiftCardsApi#getGiftCard");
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
| **giftCardId** | **Long**| The gift card ID. | |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

<a id="getGiftCards"></a>
# **getGiftCards**
> GiftCardsResponse getGiftCards(paginated, page)

Gets the webstore&#39;s gift cards.

Returns every gift card, newest first. With &#x60;paginated&#x3D;true&#x60; it returns 25 per page and adds &#x60;meta.pagination&#x60;.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.GiftCardsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    GiftCardsApi apiInstance = new GiftCardsApi(defaultClient);
    String paginated = "true"; // String | `true` to return 25 gift cards per page.
    Integer page = 1; // Integer | The page to return when `paginated=true`.
    try {
      GiftCardsResponse result = apiInstance.getGiftCards(paginated, page);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling GiftCardsApi#getGiftCards");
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
| **paginated** | **String**| &#x60;true&#x60; to return 25 gift cards per page. | [optional] [enum: true, false] |
| **page** | **Integer**| The page to return when &#x60;paginated&#x3D;true&#x60;. | [optional] [default to 1] |

### Return type

[**GiftCardsResponse**](GiftCardsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift cards. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="lookupGiftCard"></a>
# **lookupGiftCard**
> GiftCardResponse lookupGiftCard(code)

Gets a gift card by its code.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.GiftCardsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    GiftCardsApi apiInstance = new GiftCardsApi(defaultClient);
    String code = "0000123456789012"; // String | The gift card code.
    try {
      GiftCardResponse result = apiInstance.lookupGiftCard(code);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling GiftCardsApi#lookupGiftCard");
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
| **code** | **String**| The gift card code. | |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

<a id="topUpGiftCard"></a>
# **topUpGiftCard**
> GiftCardResponse topUpGiftCard(giftCardId, topUpGiftCardRequest)

Adds balance to a gift card.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.GiftCardsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    GiftCardsApi apiInstance = new GiftCardsApi(defaultClient);
    Long giftCardId = 123L; // Long | The gift card ID.
    TopUpGiftCardRequest topUpGiftCardRequest = new TopUpGiftCardRequest(); // TopUpGiftCardRequest | 
    try {
      GiftCardResponse result = apiInstance.topUpGiftCard(giftCardId, topUpGiftCardRequest);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling GiftCardsApi#topUpGiftCard");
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
| **giftCardId** | **Long**| The gift card ID. | |
| **topUpGiftCardRequest** | [**TopUpGiftCardRequest**](TopUpGiftCardRequest.md)|  | |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The gift card after the top-up. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |
| **422** | The change could not be made. |  -  |

<a id="voidGiftCard"></a>
# **voidGiftCard**
> GiftCardResponse voidGiftCard(giftCardId)

Voids a gift card.

The gift card is kept, with &#x60;void&#x60; set to true. Returns the gift card.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.GiftCardsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    GiftCardsApi apiInstance = new GiftCardsApi(defaultClient);
    Long giftCardId = 123L; // Long | The gift card ID.
    try {
      GiftCardResponse result = apiInstance.voidGiftCard(giftCardId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling GiftCardsApi#voidGiftCard");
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
| **giftCardId** | **Long**| The gift card ID. | |

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The voided gift card. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

