# TebexPlugin\BansAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateBan**](BansAPI.md#CreateBan) | **Post** /bans | Bans a player or IP address from the webstore.
[**DeleteBan**](BansAPI.md#DeleteBan) | **Delete** /bans/{player} | Removes a player&#39;s ban.
[**GetBans**](BansAPI.md#GetBans) | **Get** /bans | Gets the webstore&#39;s bans.



## CreateBan

> BanResponse CreateBan(ctx).CreateBanRequest(createBanRequest).Execute()

Bans a player or IP address from the webstore.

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
	createBanRequest := *openapiclient.NewCreateBanRequest() // CreateBanRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BansAPI.CreateBan(context.Background()).CreateBanRequest(createBanRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BansAPI.CreateBan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateBan`: BanResponse
	fmt.Fprintf(os.Stdout, "Response from `BansAPI.CreateBan`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateBanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createBanRequest** | [**CreateBanRequest**](CreateBanRequest.md) |  | 

### Return type

[**BanResponse**](BanResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteBan

> DeleteBan(ctx, player).Execute()

Removes a player's ban.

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
	player := "TebexDev" // string | The banned player's platform ID or username.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.BansAPI.DeleteBan(context.Background(), player).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BansAPI.DeleteBan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**player** | **string** | The banned player&#39;s platform ID or username. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBans

> BansResponse GetBans(ctx).Execute()

Gets the webstore's bans.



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BansAPI.GetBans(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BansAPI.GetBans``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBans`: BansResponse
	fmt.Fprintf(os.Stdout, "Response from `BansAPI.GetBans`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetBansRequest struct via the builder pattern


### Return type

[**BansResponse**](BansResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

