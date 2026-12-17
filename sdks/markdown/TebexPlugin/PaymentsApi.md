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


<a name="addPaymentNote"></a>
# **addPaymentNote**
> addPaymentNote(transactionId, PaymentNoteRequest)

Adds a note to a payment.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **transactionId** | **String**| The payment&#39;s transaction ID. | [default to null] |
| **PaymentNoteRequest** | [**PaymentNoteRequest**](../Models/PaymentNoteRequest.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="createPayment"></a>
# **createPayment**
> createPayment(CreatePaymentRequest)

Creates a manual payment.

    Creates a payment for a player, as if they had bought the packages. Identify the player with &#x60;username_id&#x60; or &#x60;ign&#x60;.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **CreatePaymentRequest** | [**CreatePaymentRequest**](../Models/CreatePaymentRequest.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="getPayment"></a>
# **getPayment**
> Payment getPayment(transactionId)

Gets a payment by its transaction ID.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **transactionId** | **String**| The payment&#39;s transaction ID. | [default to null] |

### Return type

[**Payment**](../Models/Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getPaymentFields"></a>
# **getPaymentFields**
> List getPaymentFields(packageId)

Gets the fields a player fills in when buying a package.

    Returns the options a package asks for (custom price, server choice, Discord login, Epic ID and the package&#39;s variables). Returns an empty array when the package has none.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **packageId** | **Long**| The package ID. | [default to null] |

### Return type

[**List**](../Models/PaymentField.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getPayments"></a>
# **getPayments**
> List getPayments(limit)

Gets the latest completed payments.

    Returns the most recent completed payments, newest first.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **limit** | **Integer**| How many payments to return, from 1 to 100. | [optional] [default to 90] |

### Return type

[**List**](../Models/Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getPaymentsPaged"></a>
# **getPaymentsPaged**
> PaymentsPage getPaymentsPaged(page, simple)

Gets all payments, 25 per page.

    Returns payments of any status, newest first, as a page. With &#x60;simple&#x3D;true&#x60; the page leaves out the totals (&#x60;total&#x60;, &#x60;last_page&#x60;, &#x60;last_page_url&#x60;), which is faster on large stores.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **page** | **Integer**| The page to return. | [optional] [default to 1] |
| **simple** | **String**| &#x60;true&#x60; to leave the totals out of the page. | [optional] [default to null] [enum: true, false] |

### Return type

[**PaymentsPage**](../Models/PaymentsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="updatePayment"></a>
# **updatePayment**
> updatePayment(transactionId, UpdatePaymentRequest)

Updates a payment&#39;s username or status.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **transactionId** | **String**| The payment&#39;s transaction ID. | [default to null] |
| **UpdatePaymentRequest** | [**UpdatePaymentRequest**](../Models/UpdatePaymentRequest.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

