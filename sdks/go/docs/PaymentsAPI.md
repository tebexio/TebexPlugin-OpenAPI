# TebexPlugin\PaymentsAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddPaymentNote**](PaymentsAPI.md#AddPaymentNote) | **Post** /payments/{transactionId}/note | Adds a note to a payment.
[**CreatePayment**](PaymentsAPI.md#CreatePayment) | **Post** /payments | Creates a manual payment.
[**GetPayment**](PaymentsAPI.md#GetPayment) | **Get** /payments/{transactionId} | Gets a payment by its transaction ID.
[**GetPaymentFields**](PaymentsAPI.md#GetPaymentFields) | **Get** /payments/fields/{packageId} | Gets the fields a player fills in when buying a package.
[**GetPayments**](PaymentsAPI.md#GetPayments) | **Get** /payments | Gets the latest completed payments.
[**GetPaymentsPaged**](PaymentsAPI.md#GetPaymentsPaged) | **Get** /payments?paged&#x3D;1 | Gets all payments, 25 per page.
[**UpdatePayment**](PaymentsAPI.md#UpdatePayment) | **Put** /payments/{transactionId} | Updates a payment&#39;s username or status.



## AddPaymentNote

> AddPaymentNote(ctx, transactionId).PaymentNoteRequest(paymentNoteRequest).Execute()

Adds a note to a payment.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	transactionId := "tbx-26929122a56954-ab1d16" // string | The payment's transaction ID.
	paymentNoteRequest := *openapiclient.NewPaymentNoteRequest("Refunded in-game items.") // PaymentNoteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PaymentsAPI.AddPaymentNote(context.Background(), transactionId).PaymentNoteRequest(paymentNoteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.AddPaymentNote``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transactionId** | **string** | The payment&#39;s transaction ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddPaymentNoteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **paymentNoteRequest** | [**PaymentNoteRequest**](PaymentNoteRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreatePayment

> CreatePayment(ctx).CreatePaymentRequest(createPaymentRequest).Execute()

Creates a manual payment.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	createPaymentRequest := *openapiclient.NewCreatePaymentRequest(float32(10), []openapiclient.CreatePaymentRequestPackagesInner{*openapiclient.NewCreatePaymentRequestPackagesInner(int64(6276316))}) // CreatePaymentRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PaymentsAPI.CreatePayment(context.Background()).CreatePaymentRequest(createPaymentRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.CreatePayment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreatePaymentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createPaymentRequest** | [**CreatePaymentRequest**](CreatePaymentRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPayment

> Payment GetPayment(ctx, transactionId).Execute()

Gets a payment by its transaction ID.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	transactionId := "tbx-26929122a56954-ab1d16" // string | The payment's transaction ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PaymentsAPI.GetPayment(context.Background(), transactionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.GetPayment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPayment`: Payment
	fmt.Fprintf(os.Stdout, "Response from `PaymentsAPI.GetPayment`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transactionId** | **string** | The payment&#39;s transaction ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPaymentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Payment**](Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPaymentFields

> []PaymentField GetPaymentFields(ctx, packageId).Execute()

Gets the fields a player fills in when buying a package.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	packageId := int64(6276316) // int64 | The package ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PaymentsAPI.GetPaymentFields(context.Background(), packageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.GetPaymentFields``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPaymentFields`: []PaymentField
	fmt.Fprintf(os.Stdout, "Response from `PaymentsAPI.GetPaymentFields`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**packageId** | **int64** | The package ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPaymentFieldsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**[]PaymentField**](PaymentField.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPayments

> []Payment GetPayments(ctx).Limit(limit).Execute()

Gets the latest completed payments.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	limit := int32(56) // int32 | How many payments to return, from 1 to 100. (optional) (default to 90)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PaymentsAPI.GetPayments(context.Background()).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.GetPayments``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPayments`: []Payment
	fmt.Fprintf(os.Stdout, "Response from `PaymentsAPI.GetPayments`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetPaymentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many payments to return, from 1 to 100. | [default to 90]

### Return type

[**[]Payment**](Payment.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPaymentsPaged

> PaymentsPage GetPaymentsPaged(ctx).Page(page).Simple(simple).Execute()

Gets all payments, 25 per page.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	page := int32(56) // int32 | The page to return. (optional) (default to 1)
	simple := "simple_example" // string | `true` to leave the totals out of the page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PaymentsAPI.GetPaymentsPaged(context.Background()).Page(page).Simple(simple).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.GetPaymentsPaged``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPaymentsPaged`: PaymentsPage
	fmt.Fprintf(os.Stdout, "Response from `PaymentsAPI.GetPaymentsPaged`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetPaymentsPagedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **int32** | The page to return. | [default to 1]
 **simple** | **string** | &#x60;true&#x60; to leave the totals out of the page. | 

### Return type

[**PaymentsPage**](PaymentsPage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdatePayment

> UpdatePayment(ctx, transactionId).UpdatePaymentRequest(updatePaymentRequest).Execute()

Updates a payment's username or status.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/tebexio/TebexPlugin"
)

func main() {
	transactionId := "tbx-26929122a56954-ab1d16" // string | The payment's transaction ID.
	updatePaymentRequest := *openapiclient.NewUpdatePaymentRequest() // UpdatePaymentRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PaymentsAPI.UpdatePayment(context.Background(), transactionId).UpdatePaymentRequest(updatePaymentRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PaymentsAPI.UpdatePayment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transactionId** | **string** | The payment&#39;s transaction ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdatePaymentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updatePaymentRequest** | [**UpdatePaymentRequest**](UpdatePaymentRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

