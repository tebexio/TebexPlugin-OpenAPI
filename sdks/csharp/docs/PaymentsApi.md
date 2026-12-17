# TebexPlugin.TebexPlugin.PaymentsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|--------|--------------|-------------|
| [**AddPaymentNote**](PaymentsApi.md#addpaymentnote) | **POST** /payments/{transactionId}/note | Adds a note to a payment. |
| [**CreatePayment**](PaymentsApi.md#createpayment) | **POST** /payments | Creates a manual payment. |
| [**GetPayment**](PaymentsApi.md#getpayment) | **GET** /payments/{transactionId} | Gets a payment by its transaction ID. |
| [**GetPaymentFields**](PaymentsApi.md#getpaymentfields) | **GET** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package. |
| [**GetPayments**](PaymentsApi.md#getpayments) | **GET** /payments | Gets the latest completed payments. |
| [**GetPaymentsPaged**](PaymentsApi.md#getpaymentspaged) | **GET** /payments?paged&#x3D;1 | Gets all payments, 25 per page. |
| [**UpdatePayment**](PaymentsApi.md#updatepayment) | **PUT** /payments/{transactionId} | Updates a payment&#39;s username or status. |

<a id="addpaymentnote"></a>
# **AddPaymentNote**
> void AddPaymentNote (string transactionId, PaymentNoteRequest paymentNoteRequest)

Adds a note to a payment.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class AddPaymentNoteExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var transactionId = tbx-26929122a56954-ab1d16;  // string | The payment's transaction ID.
            var paymentNoteRequest = new PaymentNoteRequest(); // PaymentNoteRequest | 

            try
            {
                // Adds a note to a payment.
                apiInstance.AddPaymentNote(transactionId, paymentNoteRequest);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.AddPaymentNote: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the AddPaymentNoteWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Adds a note to a payment.
    apiInstance.AddPaymentNoteWithHttpInfo(transactionId, paymentNoteRequest);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.AddPaymentNoteWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **transactionId** | **string** | The payment&#39;s transaction ID. |  |
| **paymentNoteRequest** | [**PaymentNoteRequest**](PaymentNoteRequest.md) |  |  |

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
| **201** | The note was added. The body is &#x60;[]&#x60;. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="createpayment"></a>
# **CreatePayment**
> void CreatePayment (CreatePaymentRequest createPaymentRequest)

Creates a manual payment.

Creates a payment for a player, as if they had bought the packages. Identify the player with `username_id` or `ign`.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class CreatePaymentExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var createPaymentRequest = new CreatePaymentRequest(); // CreatePaymentRequest | 

            try
            {
                // Creates a manual payment.
                apiInstance.CreatePayment(createPaymentRequest);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.CreatePayment: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the CreatePaymentWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Creates a manual payment.
    apiInstance.CreatePaymentWithHttpInfo(createPaymentRequest);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.CreatePaymentWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **createPaymentRequest** | [**CreatePaymentRequest**](CreatePaymentRequest.md) |  |  |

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
| **204** | The payment was created. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getpayment"></a>
# **GetPayment**
> Payment GetPayment (string transactionId)

Gets a payment by its transaction ID.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetPaymentExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var transactionId = tbx-26929122a56954-ab1d16;  // string | The payment's transaction ID.

            try
            {
                // Gets a payment by its transaction ID.
                Payment result = apiInstance.GetPayment(transactionId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.GetPayment: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetPaymentWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets a payment by its transaction ID.
    ApiResponse<Payment> response = apiInstance.GetPaymentWithHttpInfo(transactionId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.GetPaymentWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **transactionId** | **string** | The payment&#39;s transaction ID. |  |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getpaymentfields"></a>
# **GetPaymentFields**
> List&lt;PaymentField&gt; GetPaymentFields (long packageId)

Gets the fields a player fills in when buying a package.

Returns the options a package asks for (custom price, server choice, Discord login, Epic ID and the package's variables). Returns an empty array when the package has none.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetPaymentFieldsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var packageId = 6276316;  // long | The package ID.

            try
            {
                // Gets the fields a player fills in when buying a package.
                List<PaymentField> result = apiInstance.GetPaymentFields(packageId);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.GetPaymentFields: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetPaymentFieldsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the fields a player fills in when buying a package.
    ApiResponse<List<PaymentField>> response = apiInstance.GetPaymentFieldsWithHttpInfo(packageId);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.GetPaymentFieldsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **packageId** | **long** | The package ID. |  |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getpayments"></a>
# **GetPayments**
> List&lt;Payment&gt; GetPayments (int? limit = null)

Gets the latest completed payments.

Returns the most recent completed payments, newest first.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetPaymentsExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var limit = 90;  // int? | How many payments to return, from 1 to 100. (optional)  (default to 90)

            try
            {
                // Gets the latest completed payments.
                List<Payment> result = apiInstance.GetPayments(limit);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.GetPayments: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetPaymentsWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets the latest completed payments.
    ApiResponse<List<Payment>> response = apiInstance.GetPaymentsWithHttpInfo(limit);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.GetPaymentsWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **limit** | **int?** | How many payments to return, from 1 to 100. | [optional] [default to 90] |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="getpaymentspaged"></a>
# **GetPaymentsPaged**
> PaymentsPage GetPaymentsPaged (int? page = null, string? simple = null)

Gets all payments, 25 per page.

Returns payments of any status, newest first, as a page. With `simple=true` the page leaves out the totals (`total`, `last_page`, `last_page_url`), which is faster on large stores.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class GetPaymentsPagedExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var page = 1;  // int? | The page to return. (optional)  (default to 1)
            var simple = "true";  // string? | `true` to leave the totals out of the page. (optional) 

            try
            {
                // Gets all payments, 25 per page.
                PaymentsPage result = apiInstance.GetPaymentsPaged(page, simple);
                Debug.WriteLine(result);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.GetPaymentsPaged: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the GetPaymentsPagedWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Gets all payments, 25 per page.
    ApiResponse<PaymentsPage> response = apiInstance.GetPaymentsPagedWithHttpInfo(page, simple);
    Debug.Write("Status Code: " + response.StatusCode);
    Debug.Write("Response Headers: " + response.Headers);
    Debug.Write("Response Body: " + response.Data);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.GetPaymentsPagedWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **page** | **int?** | The page to return. | [optional] [default to 1] |
| **simple** | **string?** | &#x60;true&#x60; to leave the totals out of the page. | [optional]  |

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

<a id="updatepayment"></a>
# **UpdatePayment**
> void UpdatePayment (string transactionId, UpdatePaymentRequest updatePaymentRequest)

Updates a payment's username or status.

### Example
```csharp
using System.Collections.Generic;
using System.Diagnostics;
using TebexPlugin.TebexPlugin;
using TebexPlugin.Client;
using TebexPlugin.Model;

namespace Example
{
    public class UpdatePaymentExample
    {
        public static void Main()
        {
            Configuration config = new Configuration();
            config.BasePath = "https://plugin.tebex.io";
            // Configure API key authorization: TebexSecret
            config.AddApiKey("X-Tebex-Secret", "YOUR_API_KEY");
            // Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
            // config.AddApiKeyPrefix("X-Tebex-Secret", "Bearer");

            var apiInstance = new PaymentsApi(config);
            var transactionId = tbx-26929122a56954-ab1d16;  // string | The payment's transaction ID.
            var updatePaymentRequest = new UpdatePaymentRequest(); // UpdatePaymentRequest | 

            try
            {
                // Updates a payment's username or status.
                apiInstance.UpdatePayment(transactionId, updatePaymentRequest);
            }
            catch (ApiException  e)
            {
                Debug.Print("Exception when calling PaymentsApi.UpdatePayment: " + e.Message);
                Debug.Print("Status Code: " + e.ErrorCode);
                Debug.Print(e.StackTrace);
            }
        }
    }
}
```

#### Using the UpdatePaymentWithHttpInfo variant
This returns an ApiResponse object which contains the response data, status code and headers.

```csharp
try
{
    // Updates a payment's username or status.
    apiInstance.UpdatePaymentWithHttpInfo(transactionId, updatePaymentRequest);
}
catch (ApiException e)
{
    Debug.Print("Exception when calling PaymentsApi.UpdatePaymentWithHttpInfo: " + e.Message);
    Debug.Print("Status Code: " + e.ErrorCode);
    Debug.Print(e.StackTrace);
}
```

### Parameters

| Name | Type | Description | Notes |
|------|------|-------------|-------|
| **transactionId** | **string** | The payment&#39;s transaction ID. |  |
| **updatePaymentRequest** | [**UpdatePaymentRequest**](UpdatePaymentRequest.md) |  |  |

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
| **204** | The payment was updated. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

