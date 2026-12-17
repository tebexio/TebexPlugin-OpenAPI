# TebexPlugin.PlayersApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_player_lookup**](PlayersApi.md#get_player_lookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans.
[**get_player_packages**](PlayersApi.md#get_player_packages) | **GET** /player/{playerId}/packages | Gets the packages a player owns.


# **get_player_lookup**
> PlayerLookup get_player_lookup(player)

Looks up a player's purchase history and bans.

Accepts a platform ID or a username. Needs the webstore to be on the Plus plan; otherwise returns `400`.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.player_lookup import PlayerLookup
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
    api_instance = TebexPlugin.PlayersApi(api_client)
    player = '76561198000000000' # str | The player's platform ID or username.

    try:
        # Looks up a player's purchase history and bans.
        api_response = api_instance.get_player_lookup(player)
        print("The response of PlayersApi->get_player_lookup:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PlayersApi->get_player_lookup: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **player** | **str**| The player&#39;s platform ID or username. | 

### Return type

[**PlayerLookup**](PlayerLookup.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The player&#39;s history. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_player_packages**
> List[PlayerPackage] get_player_packages(player_id, package=package)

Gets the packages a player owns.

Returns the packages from the player's completed payments, including packages gifted to them, that have not expired.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.player_package import PlayerPackage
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
    api_instance = TebexPlugin.PlayersApi(api_client)
    player_id = '76561198000000000' # str | The player's platform ID.
    package = '6276316,6276317' # str | Comma-separated package IDs. Only these packages are returned. (optional)

    try:
        # Gets the packages a player owns.
        api_response = api_instance.get_player_packages(player_id, package=package)
        print("The response of PlayersApi->get_player_packages:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PlayersApi->get_player_packages: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **player_id** | **str**| The player&#39;s platform ID. | 
 **package** | **str**| Comma-separated package IDs. Only these packages are returned. | [optional] 

### Return type

[**List[PlayerPackage]**](PlayerPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The packages. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

