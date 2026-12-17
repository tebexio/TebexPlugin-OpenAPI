# TebexPlugin.PlatformApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_latest_plugin_version**](PlatformApi.md#get_latest_plugin_version) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform.
[**ping**](PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable.


# **get_latest_plugin_version**
> PluginVersion get_latest_plugin_version(platform)

Gets the latest released plugin version for a platform.

Does not need a secret key. Returns `404` when the platform is unknown.

### Example


```python
import TebexPlugin
from TebexPlugin.models.plugin_version import PluginVersion
from TebexPlugin.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://plugin.tebex.io
# See configuration.py for a list of all supported configuration parameters.
configuration = TebexPlugin.Configuration(
    host = "https://plugin.tebex.io"
)


# Enter a context with an instance of the API client
with TebexPlugin.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = TebexPlugin.PlatformApi(api_client)
    platform = 'bukkit' # str | The plugin platform, for example `bukkit`.

    try:
        # Gets the latest released plugin version for a platform.
        api_response = api_instance.get_latest_plugin_version(platform)
        print("The response of PlatformApi->get_latest_plugin_version:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PlatformApi->get_latest_plugin_version: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **str**| The plugin platform, for example &#x60;bukkit&#x60;. | 

### Return type

[**PluginVersion**](PluginVersion.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The latest version. |  -  |
**404** | No version is published for this platform. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ping**
> str ping()

Checks that the API is reachable.

Returns the text `OK`. Does not need a secret key.

### Example


```python
import TebexPlugin
from TebexPlugin.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://plugin.tebex.io
# See configuration.py for a list of all supported configuration parameters.
configuration = TebexPlugin.Configuration(
    host = "https://plugin.tebex.io"
)


# Enter a context with an instance of the API client
with TebexPlugin.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = TebexPlugin.PlatformApi(api_client)

    try:
        # Checks that the API is reachable.
        api_response = api_instance.ping()
        print("The response of PlatformApi->ping:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PlatformApi->ping: %s\n" % e)
```



### Parameters

This endpoint does not need any parameter.

### Return type

**str**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: text/plain

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The API is reachable. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

