# TebexPlugin\PlayersAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetPlayerLookup**](PlayersAPI.md#GetPlayerLookup) | **Get** /user/{player} | Looks up a player&#39;s purchase history and bans.
[**GetPlayerPackages**](PlayersAPI.md#GetPlayerPackages) | **Get** /player/{playerId}/packages | Gets the packages a player owns.



## GetPlayerLookup

> PlayerLookup GetPlayerLookup(ctx, player).Execute()

Looks up a player's purchase history and bans.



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
	player := "76561198000000000" // string | The player's platform ID or username.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlayersAPI.GetPlayerLookup(context.Background(), player).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayersAPI.GetPlayerLookup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPlayerLookup`: PlayerLookup
	fmt.Fprintf(os.Stdout, "Response from `PlayersAPI.GetPlayerLookup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**player** | **string** | The player&#39;s platform ID or username. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPlayerLookupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**PlayerLookup**](PlayerLookup.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPlayerPackages

> []PlayerPackage GetPlayerPackages(ctx, playerId).Package_(package_).Execute()

Gets the packages a player owns.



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
	playerId := "76561198000000000" // string | The player's platform ID.
	package_ := "6276316,6276317" // string | Comma-separated package IDs. Only these packages are returned. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlayersAPI.GetPlayerPackages(context.Background(), playerId).Package_(package_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayersAPI.GetPlayerPackages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPlayerPackages`: []PlayerPackage
	fmt.Fprintf(os.Stdout, "Response from `PlayersAPI.GetPlayerPackages`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playerId** | **string** | The player&#39;s platform ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPlayerPackagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **package_** | **string** | Comma-separated package IDs. Only these packages are returned. | 

### Return type

[**[]PlayerPackage**](PlayerPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

