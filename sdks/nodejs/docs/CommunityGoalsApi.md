# TebexPluginApi.CommunityGoalsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getCommunityGoal**](CommunityGoalsApi.md#getCommunityGoal) | **GET** /community_goals/{communityGoalId} | Gets a community goal.
[**getCommunityGoals**](CommunityGoalsApi.md#getCommunityGoals) | **GET** /community_goals | Gets the webstore&#39;s community goals.



## getCommunityGoal

> CommunityGoal getCommunityGoal(communityGoalId)

Gets a community goal.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CommunityGoalsApi();
let communityGoalId = 123; // Number | The community goal ID.
apiInstance.getCommunityGoal(communityGoalId, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **communityGoalId** | **Number**| The community goal ID. | 

### Return type

[**CommunityGoal**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getCommunityGoals

> [CommunityGoal] getCommunityGoals()

Gets the webstore&#39;s community goals.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.CommunityGoalsApi();
apiInstance.getCommunityGoals((error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**[CommunityGoal]**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

