# InformationApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getWebstoreInfo**](InformationApi.md#getWebstoreInfo) | **GET** /information | Gets the webstore and game server that the secret key belongs to. |
| [**setServerInformation**](InformationApi.md#setServerInformation) | **POST** /information | Sends information about the game server. |


<a name="getWebstoreInfo"></a>
# **getWebstoreInfo**
> WebstoreInformation getWebstoreInfo()

Gets the webstore and game server that the secret key belongs to.

    Plugins should call this on startup to check the secret key. The first call also marks the game server as set up in the control panel.

### Parameters
This endpoint does not need any parameter.

### Return type

[**WebstoreInformation**](../Models/WebstoreInformation.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="setServerInformation"></a>
# **setServerInformation**
> setServerInformation(request\_body)

Sends information about the game server.

    Stores information about the game server, for server types that use it (such as Discord). The body is passed to the server type&#39;s handler; for other server types it is ignored.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **request\_body** | [**Map**](../Models/AnyType.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

