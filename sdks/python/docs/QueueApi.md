# TebexPlugin.QueueApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**delete_commands**](QueueApi.md#delete_commands) | **DELETE** /queue | Removes commands from the queue after they have run.
[**get_due_players**](QueueApi.md#get_due_players) | **GET** /queue | Gets the players who have commands waiting to run.
[**get_offline_commands**](QueueApi.md#get_offline_commands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online.
[**get_online_commands**](QueueApi.md#get_online_commands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player.


# **delete_commands**
> delete_commands(delete_commands_request)

Removes commands from the queue after they have run.

Removes the given commands so they are not returned again.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.delete_commands_request import DeleteCommandsRequest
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
    api_instance = TebexPlugin.QueueApi(api_client)
    delete_commands_request = TebexPlugin.DeleteCommandsRequest() # DeleteCommandsRequest | 

    try:
        # Removes commands from the queue after they have run.
        api_instance.delete_commands(delete_commands_request)
    except Exception as e:
        print("Exception when calling QueueApi->delete_commands: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **delete_commands_request** | [**DeleteCommandsRequest**](DeleteCommandsRequest.md)|  | 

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
**204** | The commands were removed. |  -  |
**400** | &#x60;ids&#x60; is missing, is not an array, or contains a value that is not a whole number. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_due_players**
> DuePlayersResponse get_due_players(var_from=var_from)

Gets the players who have commands waiting to run.

Returns each player that has at least one command that needs them to be online, and whether there are offline commands to run. Call it again after `meta.next_check` seconds.  Only commands queued in the last 9 months are included, unless `from` is given.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.due_players_response import DuePlayersResponse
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
    api_instance = TebexPlugin.QueueApi(api_client)
    var_from = '2025-01-01' # str | Only include commands queued on or after this date. Any date PHP can parse. (optional)

    try:
        # Gets the players who have commands waiting to run.
        api_response = api_instance.get_due_players(var_from=var_from)
        print("The response of QueueApi->get_due_players:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling QueueApi->get_due_players: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **var_from** | **str**| Only include commands queued on or after this date. Any date PHP can parse. | [optional] 

### Return type

[**DuePlayersResponse**](DuePlayersResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The players with commands waiting. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**422** | &#x60;from&#x60; is not a valid date. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_offline_commands**
> OfflineCommandsResponse get_offline_commands()

Gets commands that can run without the player being online.

Returns up to 500 commands. `meta.limited` is true when more are waiting; delete the ones that ran and call this again.  `player.id` is Tebex's internal player ID (a string here). `player.uuid` is the player's platform ID (a Steam64 ID, an XUID, a Minecraft UUID without dashes, ...) and is what replaces `{id}` in a command. It is null for offline-mode Minecraft stores.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.offline_commands_response import OfflineCommandsResponse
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
    api_instance = TebexPlugin.QueueApi(api_client)

    try:
        # Gets commands that can run without the player being online.
        api_response = api_instance.get_offline_commands()
        print("The response of QueueApi->get_offline_commands:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling QueueApi->get_offline_commands: %s\n" % e)
```



### Parameters

This endpoint does not need any parameter.

### Return type

[**OfflineCommandsResponse**](OfflineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The offline commands. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_online_commands**
> OnlineCommandsResponse get_online_commands(player_id)

Gets the commands waiting for an online player.

Run these commands only while the player is on the server. Commands that are not deleted with `DELETE /queue` are returned again.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.online_commands_response import OnlineCommandsResponse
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
    api_instance = TebexPlugin.QueueApi(api_client)
    player_id = 1 # int | The player's `id` from `GET /queue`.

    try:
        # Gets the commands waiting for an online player.
        api_response = api_instance.get_online_commands(player_id)
        print("The response of QueueApi->get_online_commands:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling QueueApi->get_online_commands: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **player_id** | **int**| The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. | 

### Return type

[**OnlineCommandsResponse**](OnlineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The player&#39;s commands. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

