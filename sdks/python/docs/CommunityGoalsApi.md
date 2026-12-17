# TebexPlugin.CommunityGoalsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_community_goal**](CommunityGoalsApi.md#get_community_goal) | **GET** /community_goals/{communityGoalId} | Gets a community goal.
[**get_community_goals**](CommunityGoalsApi.md#get_community_goals) | **GET** /community_goals | Gets the webstore&#39;s community goals.


# **get_community_goal**
> CommunityGoal get_community_goal(community_goal_id)

Gets a community goal.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.community_goal import CommunityGoal
from TebexPlugin.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://plugin.tebex.io
# See configuration.py for a list of all supported configuration parameters.
configuration = TebexPlugin.Configuration(
    host = "https://plugin.tebex.io"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure API key authorization: TebexSecret
configuration.api_key['TebexSecret'] = os.environ["API_KEY"]

# Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
# configuration.api_key_prefix['TebexSecret'] = 'Bearer'

# Enter a context with an instance of the API client
with TebexPlugin.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = TebexPlugin.CommunityGoalsApi(api_client)
    community_goal_id = 123 # int | The community goal ID.

    try:
        # Gets a community goal.
        api_response = api_instance.get_community_goal(community_goal_id)
        print("The response of CommunityGoalsApi->get_community_goal:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CommunityGoalsApi->get_community_goal: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **community_goal_id** | **int**| The community goal ID. | 

### Return type

[**CommunityGoal**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The community goal. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_community_goals**
> List[CommunityGoal] get_community_goals()

Gets the webstore's community goals.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.community_goal import CommunityGoal
from TebexPlugin.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://plugin.tebex.io
# See configuration.py for a list of all supported configuration parameters.
configuration = TebexPlugin.Configuration(
    host = "https://plugin.tebex.io"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure API key authorization: TebexSecret
configuration.api_key['TebexSecret'] = os.environ["API_KEY"]

# Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
# configuration.api_key_prefix['TebexSecret'] = 'Bearer'

# Enter a context with an instance of the API client
with TebexPlugin.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = TebexPlugin.CommunityGoalsApi(api_client)

    try:
        # Gets the webstore's community goals.
        api_response = api_instance.get_community_goals()
        print("The response of CommunityGoalsApi->get_community_goals:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CommunityGoalsApi->get_community_goals: %s\n" % e)
```



### Parameters

This endpoint does not need any parameter.

### Return type

[**List[CommunityGoal]**](CommunityGoal.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The community goals. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

