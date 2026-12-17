# TebexPlugin\QueueAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteCommands**](QueueAPI.md#DeleteCommands) | **Delete** /queue | Removes commands from the queue after they have run.
[**GetDuePlayers**](QueueAPI.md#GetDuePlayers) | **Get** /queue | Gets the players who have commands waiting to run.
[**GetOfflineCommands**](QueueAPI.md#GetOfflineCommands) | **Get** /queue/offline-commands | Gets commands that can run without the player being online.
[**GetOnlineCommands**](QueueAPI.md#GetOnlineCommands) | **Get** /queue/online-commands/{playerId} | Gets the commands waiting for an online player.



## DeleteCommands

> DeleteCommands(ctx).DeleteCommandsRequest(deleteCommandsRequest).Execute()

Removes commands from the queue after they have run.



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
	deleteCommandsRequest := *openapiclient.NewDeleteCommandsRequest([]int64{int64(123)}) // DeleteCommandsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.QueueAPI.DeleteCommands(context.Background()).DeleteCommandsRequest(deleteCommandsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QueueAPI.DeleteCommands``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCommandsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteCommandsRequest** | [**DeleteCommandsRequest**](DeleteCommandsRequest.md) |  | 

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


## GetDuePlayers

> DuePlayersResponse GetDuePlayers(ctx).From(from).Execute()

Gets the players who have commands waiting to run.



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
	from := "2025-01-01" // string | Only include commands queued on or after this date. Any date PHP can parse. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QueueAPI.GetDuePlayers(context.Background()).From(from).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QueueAPI.GetDuePlayers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDuePlayers`: DuePlayersResponse
	fmt.Fprintf(os.Stdout, "Response from `QueueAPI.GetDuePlayers`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetDuePlayersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **from** | **string** | Only include commands queued on or after this date. Any date PHP can parse. | 

### Return type

[**DuePlayersResponse**](DuePlayersResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOfflineCommands

> OfflineCommandsResponse GetOfflineCommands(ctx).Execute()

Gets commands that can run without the player being online.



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
	resp, r, err := apiClient.QueueAPI.GetOfflineCommands(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QueueAPI.GetOfflineCommands``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOfflineCommands`: OfflineCommandsResponse
	fmt.Fprintf(os.Stdout, "Response from `QueueAPI.GetOfflineCommands`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfflineCommandsRequest struct via the builder pattern


### Return type

[**OfflineCommandsResponse**](OfflineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOnlineCommands

> OnlineCommandsResponse GetOnlineCommands(ctx, playerId).Execute()

Gets the commands waiting for an online player.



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
	playerId := int64(1) // int64 | The player's `id` from `GET /queue`.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QueueAPI.GetOnlineCommands(context.Background(), playerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QueueAPI.GetOnlineCommands``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnlineCommands`: OnlineCommandsResponse
	fmt.Fprintf(os.Stdout, "Response from `QueueAPI.GetOnlineCommands`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playerId** | **int64** | The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnlineCommandsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OnlineCommandsResponse**](OnlineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

