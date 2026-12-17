# TebexPlugin.EventsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**send_events**](EventsApi.md#send_events) | **POST** /events | Reports player events, such as joins.


# **send_events**
> send_events(event)

Reports player events, such as joins.

Send up to 1000 events at once. Only `server.join` events are stored; other event types are accepted and dropped.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.event import Event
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
    api_instance = TebexPlugin.EventsApi(api_client)
    event = [TebexPlugin.Event()] # List[Event] | 

    try:
        # Reports player events, such as joins.
        api_instance.send_events(event)
    except Exception as e:
        print("Exception when calling EventsApi->send_events: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **event** | [**List[Event]**](Event.md)|  | 

### Return type

void (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**204** | The events were accepted. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

