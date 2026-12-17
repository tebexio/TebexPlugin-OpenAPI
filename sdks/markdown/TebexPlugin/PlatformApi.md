# PlatformApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getLatestPluginVersion**](PlatformApi.md#getLatestPluginVersion) | **GET** /versions/{platform} | Gets the latest released plugin version for a platform. |
| [**ping**](PlatformApi.md#ping) | **GET** /ping | Checks that the API is reachable. |


<a name="getLatestPluginVersion"></a>
# **getLatestPluginVersion**
> PluginVersion getLatestPluginVersion(platform)

Gets the latest released plugin version for a platform.

    Does not need a secret key. Returns &#x60;404&#x60; when the platform is unknown.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **platform** | **String**| The plugin platform, for example &#x60;bukkit&#x60;. | [default to null] |

### Return type

[**PluginVersion**](../Models/PluginVersion.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="ping"></a>
# **ping**
> String ping()

Checks that the API is reachable.

    Returns the text &#x60;OK&#x60;. Does not need a secret key.

### Parameters
This endpoint does not need any parameter.

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/plain

