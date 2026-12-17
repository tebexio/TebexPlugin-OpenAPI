# PaymentsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**addPaymentNote**](PaymentsApi.md#addPaymentNote) | **POST** /payments/{transactionId}/note | Adds a note to a payment. |
| [**createPayment**](PaymentsApi.md#createPayment) | **POST** /payments | Creates a manual payment. |
| [**getPayment**](PaymentsApi.md#getPayment) | **GET** /payments/{transactionId} | Gets a payment by its transaction ID. |
| [**getPaymentFields**](PaymentsApi.md#getPaymentFields) | **GET** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package. |
| [**getPayments**](PaymentsApi.md#getPayments) | **GET** /payments | Gets the latest completed payments. |
| [**getPaymentsPaged**](PaymentsApi.md#getPaymentsPaged) | **GET** /payments?paged&#x3D;1 | Gets all payments, 25 per page. |
| [**updatePayment**](PaymentsApi.md#updatePayment) | **PUT** /payments/{transactionId} | Updates a payment&#39;s username or status. |


<a id="addPaymentNote"></a>
# **addPaymentNote**
> addPaymentNote(transactionId, paymentNoteRequest)

Adds a note to a payment.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    String transactionId = "tbx-26929122a56954-ab1d16"; // String | The payment's transaction ID.
    PaymentNoteRequest paymentNoteRequest = new PaymentNoteRequest(); // PaymentNoteRequest | 
    try {
      apiInstance.addPaymentNote(transactionId, paymentNoteRequest);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#addPaymentNote");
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
| **transactionId** | **String**| The payment&#39;s transaction ID. | |
| **paymentNoteRequest** | [**PaymentNoteRequest**](PaymentNoteRequest.md)|  | |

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
| **201** | The note was added. The body is &#x60;[]&#x60;. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="createPayment"></a>
# **createPayment**
> createPayment(createPaymentRequest)

Creates a manual payment.

Creates a payment for a player, as if they had bought the packages. Identify the player with &#x60;username_id&#x60; or &#x60;ign&#x60;.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    CreatePaymentRequest createPaymentRequest = new CreatePaymentRequest(); // CreatePaymentRequest | 
    try {
      apiInstance.createPayment(createPaymentRequest);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#createPayment");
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
| **createPaymentRequest** | [**CreatePaymentRequest**](CreatePaymentRequest.md)|  | |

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
| **204** | The payment was created. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="getPayment"></a>
# **getPayment**
> Payment getPayment(transactionId)

Gets a payment by its transaction ID.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    String transactionId = "tbx-26929122a56954-ab1d16"; // String | The payment's transaction ID.
    try {
      Payment result = apiInstance.getPayment(transactionId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#getPayment");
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
| **transactionId** | **String**| The payment&#39;s transaction ID. | |

### Return type

[**Payment**](Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The payment. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The payment does not exist or belongs to another webstore. The body is &#x60;[]&#x60;. |  -  |

<a id="getPaymentFields"></a>
# **getPaymentFields**
> List&lt;PaymentField&gt; getPaymentFields(packageId)

Gets the fields a player fills in when buying a package.

Returns the options a package asks for (custom price, server choice, Discord login, Epic ID and the package&#39;s variables). Returns an empty array when the package has none.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    Long packageId = 6276316L; // Long | The package ID.
    try {
      List<PaymentField> result = apiInstance.getPaymentFields(packageId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#getPaymentFields");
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
| **packageId** | **Long**| The package ID. | |

### Return type

[**List&lt;PaymentField&gt;**](PaymentField.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The fields. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
| **404** | The resource does not exist or belongs to another webstore. |  -  |

<a id="getPayments"></a>
# **getPayments**
> List&lt;Payment&gt; getPayments(limit)

Gets the latest completed payments.

Returns the most recent completed payments, newest first.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    Integer limit = 90; // Integer | How many payments to return, from 1 to 100.
    try {
      List<Payment> result = apiInstance.getPayments(limit);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#getPayments");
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
| **limit** | **Integer**| How many payments to return, from 1 to 100. | [optional] [default to 90] |

### Return type

[**List&lt;Payment&gt;**](Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The payments. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="getPaymentsPaged"></a>
# **getPaymentsPaged**
> PaymentsPage getPaymentsPaged(page, simple)

Gets all payments, 25 per page.

Returns payments of any status, newest first, as a page. With &#x60;simple&#x3D;true&#x60; the page leaves out the totals (&#x60;total&#x60;, &#x60;last_page&#x60;, &#x60;last_page_url&#x60;), which is faster on large stores.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    Integer page = 1; // Integer | The page to return.
    String simple = "true"; // String | `true` to leave the totals out of the page.
    try {
      PaymentsPage result = apiInstance.getPaymentsPaged(page, simple);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#getPaymentsPaged");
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
| **page** | **Integer**| The page to return. | [optional] [default to 1] |
| **simple** | **String**| &#x60;true&#x60; to leave the totals out of the page. | [optional] [enum: true, false] |

### Return type

[**PaymentsPage**](PaymentsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | A page of payments. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="updatePayment"></a>
# **updatePayment**
> updatePayment(transactionId, updatePaymentRequest)

Updates a payment&#39;s username or status.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PaymentsApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PaymentsApi apiInstance = new PaymentsApi(defaultClient);
    String transactionId = "tbx-26929122a56954-ab1d16"; // String | The payment's transaction ID.
    UpdatePaymentRequest updatePaymentRequest = new UpdatePaymentRequest(); // UpdatePaymentRequest | 
    try {
      apiInstance.updatePayment(transactionId, updatePaymentRequest);
    } catch (ApiException e) {
      System.err.println("Exception when calling PaymentsApi#updatePayment");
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
| **transactionId** | **String**| The payment&#39;s transaction ID. | |
| **updatePaymentRequest** | [**UpdatePaymentRequest**](UpdatePaymentRequest.md)|  | |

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
| **204** | The payment was updated. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

