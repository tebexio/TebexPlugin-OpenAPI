# TebexPlugin\CheckoutAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateCheckoutUrl**](CheckoutAPI.md#CreateCheckoutUrl) | **Post** /checkout | Creates a checkout link for a player.



## CreateCheckoutUrl

> CheckoutUrl CreateCheckoutUrl(ctx).CheckoutRequest(checkoutRequest).Execute()

Creates a checkout link for a player.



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
	checkoutRequest := *openapiclient.NewCheckoutRequest() // CheckoutRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CheckoutAPI.CreateCheckoutUrl(context.Background()).CheckoutRequest(checkoutRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CheckoutAPI.CreateCheckoutUrl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCheckoutUrl`: CheckoutUrl
	fmt.Fprintf(os.Stdout, "Response from `CheckoutAPI.CreateCheckoutUrl`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCheckoutUrlRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **checkoutRequest** | [**CheckoutRequest**](CheckoutRequest.md) |  | 

### Return type

[**CheckoutUrl**](CheckoutUrl.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

