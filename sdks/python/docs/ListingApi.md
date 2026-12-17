# TebexPlugin.ListingApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_listing**](ListingApi.md#get_listing) | **GET** /listing | Gets the categories and packages for the in-game store.


# **get_listing**
> ListingResponse get_listing()

Gets the categories and packages for the in-game store.

Returns the store's top-level categories with their subcategories and packages, with any active sale discounts applied. Restricted categories, disabled packages, unpublished packages and categories with no packages are left out. When the store filters packages by server, only this server's packages are included.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.listing_response import ListingResponse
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
    api_instance = TebexPlugin.ListingApi(api_client)

    try:
        # Gets the categories and packages for the in-game store.
        api_response = api_instance.get_listing()
        print("The response of ListingApi->get_listing:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling ListingApi->get_listing: %s\n" % e)
```



### Parameters

This endpoint does not need any parameter.

### Return type

[**ListingResponse**](ListingResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The listing. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

