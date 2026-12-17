# TebexPlugin.GiftCardsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**create_gift_card**](GiftCardsApi.md#create_gift_card) | **POST** /gift-cards | Creates a gift card.
[**get_gift_card**](GiftCardsApi.md#get_gift_card) | **GET** /gift-cards/{giftCardId} | Gets a gift card.
[**get_gift_cards**](GiftCardsApi.md#get_gift_cards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards.
[**lookup_gift_card**](GiftCardsApi.md#lookup_gift_card) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code.
[**top_up_gift_card**](GiftCardsApi.md#top_up_gift_card) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card.
[**void_gift_card**](GiftCardsApi.md#void_gift_card) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card.


# **create_gift_card**
> GiftCardResponse create_gift_card(create_gift_card_request)

Creates a gift card.

The amount cannot be more than the store's maximum basket value.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.create_gift_card_request import CreateGiftCardRequest
from TebexPlugin.models.gift_card_response import GiftCardResponse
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
    api_instance = TebexPlugin.GiftCardsApi(api_client)
    create_gift_card_request = TebexPlugin.CreateGiftCardRequest() # CreateGiftCardRequest | 

    try:
        # Creates a gift card.
        api_response = api_instance.create_gift_card(create_gift_card_request)
        print("The response of GiftCardsApi->create_gift_card:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling GiftCardsApi->create_gift_card: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **create_gift_card_request** | [**CreateGiftCardRequest**](CreateGiftCardRequest.md)|  | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The gift card that was created. |  -  |
**400** | The request was not valid. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_gift_card**
> GiftCardResponse get_gift_card(gift_card_id)

Gets a gift card.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.gift_card_response import GiftCardResponse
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
    api_instance = TebexPlugin.GiftCardsApi(api_client)
    gift_card_id = 123 # int | The gift card ID.

    try:
        # Gets a gift card.
        api_response = api_instance.get_gift_card(gift_card_id)
        print("The response of GiftCardsApi->get_gift_card:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling GiftCardsApi->get_gift_card: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **gift_card_id** | **int**| The gift card ID. | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The gift card. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_gift_cards**
> GiftCardsResponse get_gift_cards(paginated=paginated, page=page)

Gets the webstore's gift cards.

Returns every gift card, newest first. With `paginated=true` it returns 25 per page and adds `meta.pagination`.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.gift_cards_response import GiftCardsResponse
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
    api_instance = TebexPlugin.GiftCardsApi(api_client)
    paginated = 'paginated_example' # str | `true` to return 25 gift cards per page. (optional)
    page = 1 # int | The page to return when `paginated=true`. (optional) (default to 1)

    try:
        # Gets the webstore's gift cards.
        api_response = api_instance.get_gift_cards(paginated=paginated, page=page)
        print("The response of GiftCardsApi->get_gift_cards:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling GiftCardsApi->get_gift_cards: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **paginated** | **str**| &#x60;true&#x60; to return 25 gift cards per page. | [optional] 
 **page** | **int**| The page to return when &#x60;paginated&#x3D;true&#x60;. | [optional] [default to 1]

### Return type

[**GiftCardsResponse**](GiftCardsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The gift cards. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **lookup_gift_card**
> GiftCardResponse lookup_gift_card(code)

Gets a gift card by its code.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.gift_card_response import GiftCardResponse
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
    api_instance = TebexPlugin.GiftCardsApi(api_client)
    code = '0000123456789012' # str | The gift card code.

    try:
        # Gets a gift card by its code.
        api_response = api_instance.lookup_gift_card(code)
        print("The response of GiftCardsApi->lookup_gift_card:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling GiftCardsApi->lookup_gift_card: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **code** | **str**| The gift card code. | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The gift card. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **top_up_gift_card**
> GiftCardResponse top_up_gift_card(gift_card_id, top_up_gift_card_request)

Adds balance to a gift card.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.gift_card_response import GiftCardResponse
from TebexPlugin.models.top_up_gift_card_request import TopUpGiftCardRequest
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
    api_instance = TebexPlugin.GiftCardsApi(api_client)
    gift_card_id = 123 # int | The gift card ID.
    top_up_gift_card_request = TebexPlugin.TopUpGiftCardRequest() # TopUpGiftCardRequest | 

    try:
        # Adds balance to a gift card.
        api_response = api_instance.top_up_gift_card(gift_card_id, top_up_gift_card_request)
        print("The response of GiftCardsApi->top_up_gift_card:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling GiftCardsApi->top_up_gift_card: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **gift_card_id** | **int**| The gift card ID. | 
 **top_up_gift_card_request** | [**TopUpGiftCardRequest**](TopUpGiftCardRequest.md)|  | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The gift card after the top-up. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |
**422** | The change could not be made. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **void_gift_card**
> GiftCardResponse void_gift_card(gift_card_id)

Voids a gift card.

The gift card is kept, with `void` set to true. Returns the gift card.

### Example

* Api Key Authentication (TebexSecret):

```python
import TebexPlugin
from TebexPlugin.models.gift_card_response import GiftCardResponse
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
    api_instance = TebexPlugin.GiftCardsApi(api_client)
    gift_card_id = 123 # int | The gift card ID.

    try:
        # Voids a gift card.
        api_response = api_instance.void_gift_card(gift_card_id)
        print("The response of GiftCardsApi->void_gift_card:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling GiftCardsApi->void_gift_card: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **gift_card_id** | **int**| The gift card ID. | 

### Return type

[**GiftCardResponse**](GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | The voided gift card. |  -  |
**403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |
**404** | The resource does not exist or belongs to another webstore. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

