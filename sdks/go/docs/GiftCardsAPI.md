# TebexPlugin\GiftCardsAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateGiftCard**](GiftCardsAPI.md#CreateGiftCard) | **Post** /gift-cards | Creates a gift card.
[**GetGiftCard**](GiftCardsAPI.md#GetGiftCard) | **Get** /gift-cards/{giftCardId} | Gets a gift card.
[**GetGiftCards**](GiftCardsAPI.md#GetGiftCards) | **Get** /gift-cards | Gets the webstore&#39;s gift cards.
[**LookupGiftCard**](GiftCardsAPI.md#LookupGiftCard) | **Get** /gift-cards/lookup/{code} | Gets a gift card by its code.
[**TopUpGiftCard**](GiftCardsAPI.md#TopUpGiftCard) | **Put** /gift-cards/{giftCardId} | Adds balance to a gift card.
[**VoidGiftCard**](GiftCardsAPI.md#VoidGiftCard) | **Delete** /gift-cards/{giftCardId} | Voids a gift card.



## CreateGiftCard

> GiftCardResponse CreateGiftCard(ctx).CreateGiftCardRequest(createGiftCardRequest).Execute()

Creates a gift card.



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
	createGiftCardRequest := *openapiclient.NewCreateGiftCardRequest(float32(10)) // CreateGiftCardRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GiftCardsAPI.CreateGiftCard(context.Background()).CreateGiftCardRequest(createGiftCardRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GiftCardsAPI.CreateGiftCard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateGiftCard`: GiftCardResponse
	fmt.Fprintf(os.Stdout, "Response from `GiftCardsAPI.CreateGiftCard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateGiftCardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createGiftCardRequest** | [**CreateGiftCardRequest**](CreateGiftCardRequest.md) |  | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGiftCard

> GiftCardResponse GetGiftCard(ctx, giftCardId).Execute()

Gets a gift card.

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
	giftCardId := int64(123) // int64 | The gift card ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GiftCardsAPI.GetGiftCard(context.Background(), giftCardId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GiftCardsAPI.GetGiftCard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGiftCard`: GiftCardResponse
	fmt.Fprintf(os.Stdout, "Response from `GiftCardsAPI.GetGiftCard`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**giftCardId** | **int64** | The gift card ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGiftCardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGiftCards

> GiftCardsResponse GetGiftCards(ctx).Paginated(paginated).Page(page).Execute()

Gets the webstore's gift cards.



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
	paginated := "paginated_example" // string | `true` to return 25 gift cards per page. (optional)
	page := int32(56) // int32 | The page to return when `paginated=true`. (optional) (default to 1)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GiftCardsAPI.GetGiftCards(context.Background()).Paginated(paginated).Page(page).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GiftCardsAPI.GetGiftCards``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGiftCards`: GiftCardsResponse
	fmt.Fprintf(os.Stdout, "Response from `GiftCardsAPI.GetGiftCards`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetGiftCardsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **paginated** | **string** | &#x60;true&#x60; to return 25 gift cards per page. | 
 **page** | **int32** | The page to return when &#x60;paginated&#x3D;true&#x60;. | [default to 1]

### Return type

[**GiftCardsResponse**](GiftCardsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LookupGiftCard

> GiftCardResponse LookupGiftCard(ctx, code).Execute()

Gets a gift card by its code.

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
	code := "0000123456789012" // string | The gift card code.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GiftCardsAPI.LookupGiftCard(context.Background(), code).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GiftCardsAPI.LookupGiftCard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LookupGiftCard`: GiftCardResponse
	fmt.Fprintf(os.Stdout, "Response from `GiftCardsAPI.LookupGiftCard`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**code** | **string** | The gift card code. | 

### Other Parameters

Other parameters are passed through a pointer to a apiLookupGiftCardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TopUpGiftCard

> GiftCardResponse TopUpGiftCard(ctx, giftCardId).TopUpGiftCardRequest(topUpGiftCardRequest).Execute()

Adds balance to a gift card.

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
	giftCardId := int64(123) // int64 | The gift card ID.
	topUpGiftCardRequest := *openapiclient.NewTopUpGiftCardRequest(float32(5)) // TopUpGiftCardRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GiftCardsAPI.TopUpGiftCard(context.Background(), giftCardId).TopUpGiftCardRequest(topUpGiftCardRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GiftCardsAPI.TopUpGiftCard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TopUpGiftCard`: GiftCardResponse
	fmt.Fprintf(os.Stdout, "Response from `GiftCardsAPI.TopUpGiftCard`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**giftCardId** | **int64** | The gift card ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiTopUpGiftCardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **topUpGiftCardRequest** | [**TopUpGiftCardRequest**](TopUpGiftCardRequest.md) |  | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VoidGiftCard

> GiftCardResponse VoidGiftCard(ctx, giftCardId).Execute()

Voids a gift card.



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
	giftCardId := int64(123) // int64 | The gift card ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GiftCardsAPI.VoidGiftCard(context.Background(), giftCardId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GiftCardsAPI.VoidGiftCard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VoidGiftCard`: GiftCardResponse
	fmt.Fprintf(os.Stdout, "Response from `GiftCardsAPI.VoidGiftCard`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**giftCardId** | **int64** | The gift card ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVoidGiftCardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

