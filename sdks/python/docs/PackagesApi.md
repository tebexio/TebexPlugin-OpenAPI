# TebexPlugin.PackagesApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_package**](PackagesApi.md#get_package) | **GET** /package/{packageId} | Gets a package.
[**get_packages**](PackagesApi.md#get_packages) | **GET** /packages | Gets all of the webstore&#39;s packages.
[**update_package**](PackagesApi.md#update_package) | **PUT** /package/{packageId} | Updates a package&#39;s name, price or disabled state.


# **get_package**
> Package get_package(package_id)

Gets a package.

An unknown package returns `400` (\"Unable to find a package with that ID\"), not `404`.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.package import Package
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
    api_instance = TebexPlugin.PackagesApi(api_client)
    package_id = 6276316 # int | The package ID.

    try:
        # Gets a package.
        api_response = api_instance.get_package(package_id)
        print("The response of PackagesApi->get_package:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PackagesApi->get_package: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **package_id** | **int**| The package ID. | 

### Return type

[**Package**](Package.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The package. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_packages**
> List[Package] get_packages(verbose=verbose)

Gets all of the webstore's packages.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.package import Package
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
    api_instance = TebexPlugin.PackagesApi(api_client)
    verbose = True # bool | When present (with any value), each package includes its `description`. (optional)

    try:
        # Gets all of the webstore's packages.
        api_response = api_instance.get_packages(verbose=verbose)
        print("The response of PackagesApi->get_packages:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling PackagesApi->get_packages: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **verbose** | **bool**| When present (with any value), each package includes its &#x60;description&#x60;. | [optional] 

### Return type

[**List[Package]**](Package.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The packages. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **update_package**
> update_package(package_id, update_package_request)

Updates a package's name, price or disabled state.

Only the fields that are sent are changed. A package locked by Tebex compliance cannot be enabled. The change is recorded in the store's security log.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.update_package_request import UpdatePackageRequest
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
    api_instance = TebexPlugin.PackagesApi(api_client)
    package_id = 6276316 # int | The package ID.
    update_package_request = TebexPlugin.UpdatePackageRequest() # UpdatePackageRequest | 

    try:
        # Updates a package's name, price or disabled state.
        api_instance.update_package(package_id, update_package_request)
    except Exception as e:
        print("Exception when calling PackagesApi->update_package: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **package_id** | **int**| The package ID. | 
 **update_package_request** | [**UpdatePackageRequest**](UpdatePackageRequest.md)|  | 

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
**200** | The package was updated. The response body is empty. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

