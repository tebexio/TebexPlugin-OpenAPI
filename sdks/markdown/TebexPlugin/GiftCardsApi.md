# GiftCardsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createGiftCard**](GiftCardsApi.md#createGiftCard) | **POST** /gift-cards | Creates a gift card. |
| [**getGiftCard**](GiftCardsApi.md#getGiftCard) | **GET** /gift-cards/{giftCardId} | Gets a gift card. |
| [**getGiftCards**](GiftCardsApi.md#getGiftCards) | **GET** /gift-cards | Gets the webstore&#39;s gift cards. |
| [**lookupGiftCard**](GiftCardsApi.md#lookupGiftCard) | **GET** /gift-cards/lookup/{code} | Gets a gift card by its code. |
| [**topUpGiftCard**](GiftCardsApi.md#topUpGiftCard) | **PUT** /gift-cards/{giftCardId} | Adds balance to a gift card. |
| [**voidGiftCard**](GiftCardsApi.md#voidGiftCard) | **DELETE** /gift-cards/{giftCardId} | Voids a gift card. |


<a name="createGiftCard"></a>
# **createGiftCard**
> GiftCardResponse createGiftCard(CreateGiftCardRequest)

Creates a gift card.

    The amount cannot be more than the store&#39;s maximum basket value.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **CreateGiftCardRequest** | [**CreateGiftCardRequest**](../Models/CreateGiftCardRequest.md)|  | |

### Return type

[**GiftCardResponse**](../Models/GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="getGiftCard"></a>
# **getGiftCard**
> GiftCardResponse getGiftCard(giftCardId)

Gets a gift card.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **giftCardId** | **Long**| The gift card ID. | [default to null] |

### Return type

[**GiftCardResponse**](../Models/GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getGiftCards"></a>
# **getGiftCards**
> GiftCardsResponse getGiftCards(paginated, page)

Gets the webstore&#39;s gift cards.

    Returns every gift card, newest first. With &#x60;paginated&#x3D;true&#x60; it returns 25 per page and adds &#x60;meta.pagination&#x60;.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **paginated** | **String**| &#x60;true&#x60; to return 25 gift cards per page. | [optional] [default to null] [enum: true, false] |
| **page** | **Integer**| The page to return when &#x60;paginated&#x3D;true&#x60;. | [optional] [default to 1] |

### Return type

[**GiftCardsResponse**](../Models/GiftCardsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="lookupGiftCard"></a>
# **lookupGiftCard**
> GiftCardResponse lookupGiftCard(code)

Gets a gift card by its code.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **code** | **String**| The gift card code. | [default to null] |

### Return type

[**GiftCardResponse**](../Models/GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="topUpGiftCard"></a>
# **topUpGiftCard**
> GiftCardResponse topUpGiftCard(giftCardId, TopUpGiftCardRequest)

Adds balance to a gift card.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **giftCardId** | **Long**| The gift card ID. | [default to null] |
| **TopUpGiftCardRequest** | [**TopUpGiftCardRequest**](../Models/TopUpGiftCardRequest.md)|  | |

### Return type

[**GiftCardResponse**](../Models/GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="voidGiftCard"></a>
# **voidGiftCard**
> GiftCardResponse voidGiftCard(giftCardId)

Voids a gift card.

    The gift card is kept, with &#x60;void&#x60; set to true. Returns the gift card.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **giftCardId** | **Long**| The gift card ID. | [default to null] |

### Return type

[**GiftCardResponse**](../Models/GiftCardResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

