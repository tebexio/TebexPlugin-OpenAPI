# BansApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createBan**](BansApi.md#createBan) | **POST** /bans | Bans a player or IP address from the webstore. |
| [**deleteBan**](BansApi.md#deleteBan) | **DELETE** /bans/{player} | Removes a player&#39;s ban. |
| [**getBans**](BansApi.md#getBans) | **GET** /bans | Gets the webstore&#39;s bans. |


<a name="createBan"></a>
# **createBan**
> BanResponse createBan(CreateBanRequest)

Bans a player or IP address from the webstore.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **CreateBanRequest** | [**CreateBanRequest**](../Models/CreateBanRequest.md)|  | |

### Return type

[**BanResponse**](../Models/BanResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="deleteBan"></a>
# **deleteBan**
> deleteBan(player)

Removes a player&#39;s ban.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **player** | **String**| The banned player&#39;s platform ID or username. | [default to null] |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getBans"></a>
# **getBans**
> BansResponse getBans()

Gets the webstore&#39;s bans.

    Returns the first 25 bans only; there is no way to request later pages.

### Parameters
This endpoint does not need any parameter.

### Return type

[**BansResponse**](../Models/BansResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

