# TebexPlugin.CheckoutApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**create_checkout_url**](CheckoutApi.md#create_checkout_url) | **POST** /checkout | Creates a checkout link for a player.


# **create_checkout_url**
> CheckoutUrl create_checkout_url(checkout_request)

Creates a checkout link for a player.

Creates a basket for the player with the package (or opens the category) and returns a link to it. Give `package_id` or `category_id`, and `username` or `username_id`.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.checkout_request import CheckoutRequest
from TebexPlugin.models.checkout_url import CheckoutUrl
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
    api_instance = TebexPlugin.CheckoutApi(api_client)
    checkout_request = TebexPlugin.CheckoutRequest() # CheckoutRequest | 

    try:
        # Creates a checkout link for a player.
        api_response = api_instance.create_checkout_url(checkout_request)
        print("The response of CheckoutApi->create_checkout_url:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CheckoutApi->create_checkout_url: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **checkout_request** | [**CheckoutRequest**](CheckoutRequest.md)|  | 

### Return type

[**CheckoutUrl**](CheckoutUrl.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**201** | The checkout link. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

