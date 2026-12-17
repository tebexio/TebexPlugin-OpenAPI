# CheckoutApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createCheckoutUrl**](CheckoutApi.md#createCheckoutUrl) | **POST** /checkout | Creates a checkout link for a player. |


<a name="createCheckoutUrl"></a>
# **createCheckoutUrl**
> CheckoutUrl createCheckoutUrl(CheckoutRequest)

Creates a checkout link for a player.

    Creates a basket for the player with the package (or opens the category) and returns a link to it. Give &#x60;package_id&#x60; or &#x60;category_id&#x60;, and &#x60;username&#x60; or &#x60;username_id&#x60;.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **CheckoutRequest** | [**CheckoutRequest**](../Models/CheckoutRequest.md)|  | |

### Return type

[**CheckoutUrl**](../Models/CheckoutUrl.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

