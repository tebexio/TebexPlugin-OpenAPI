# AnalyticsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**sendStartupAnalytics**](AnalyticsApi.md#sendStartupAnalytics) | **POST** /analytics/startup | Reports that the plugin started. |


<a name="sendStartupAnalytics"></a>
# **sendStartupAnalytics**
> sendStartupAnalytics(request\_body)

Reports that the plugin started.

    Accepts any body and stores nothing.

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

