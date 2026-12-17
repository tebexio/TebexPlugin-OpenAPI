# TebexPlugin\CommunityGoalsAPI

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetCommunityGoal**](CommunityGoalsAPI.md#GetCommunityGoal) | **Get** /community_goals/{communityGoalId} | Gets a community goal.
[**GetCommunityGoals**](CommunityGoalsAPI.md#GetCommunityGoals) | **Get** /community_goals | Gets the webstore&#39;s community goals.



## GetCommunityGoal

> CommunityGoal GetCommunityGoal(ctx, communityGoalId).Execute()

Gets a community goal.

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
	communityGoalId := int64(123) // int64 | The community goal ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CommunityGoalsAPI.GetCommunityGoal(context.Background(), communityGoalId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CommunityGoalsAPI.GetCommunityGoal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCommunityGoal`: CommunityGoal
	fmt.Fprintf(os.Stdout, "Response from `CommunityGoalsAPI.GetCommunityGoal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**communityGoalId** | **int64** | The community goal ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCommunityGoalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CommunityGoal**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCommunityGoals

> []CommunityGoal GetCommunityGoals(ctx).Execute()

Gets the webstore's community goals.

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
	resp, r, err := apiClient.CommunityGoalsAPI.GetCommunityGoals(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CommunityGoalsAPI.GetCommunityGoals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCommunityGoals`: []CommunityGoal
	fmt.Fprintf(os.Stdout, "Response from `CommunityGoalsAPI.GetCommunityGoals`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetCommunityGoalsRequest struct via the builder pattern


### Return type

[**[]CommunityGoal**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

