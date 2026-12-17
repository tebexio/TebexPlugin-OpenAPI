# CommunityGoalsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCommunityGoal**](CommunityGoalsApi.md#getCommunityGoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal. |
| [**getCommunityGoals**](CommunityGoalsApi.md#getCommunityGoals) | **GET** /community_goals | Gets the webstore&#39;s community goals. |


<a name="getCommunityGoal"></a>
# **getCommunityGoal**
> CommunityGoal getCommunityGoal(communityGoalId)

Gets a community goal.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **communityGoalId** | **Long**| The community goal ID. | [default to null] |

### Return type

[**CommunityGoal**](../Models/CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCommunityGoals"></a>
# **getCommunityGoals**
> List getCommunityGoals()

Gets the webstore&#39;s community goals.

### Parameters
This endpoint does not need any parameter.

### Return type

[**List**](../Models/CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

