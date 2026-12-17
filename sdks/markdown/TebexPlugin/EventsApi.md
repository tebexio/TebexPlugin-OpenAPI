# EventsApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**sendEvents**](EventsApi.md#sendEvents) | **POST** /events | Reports player events, such as joins. |


<a name="sendEvents"></a>
# **sendEvents**
> sendEvents(Event)

Reports player events, such as joins.

    Send up to 1000 events at once. Only &#x60;server.join&#x60; events are stored; other event types are accepted and dropped.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **Event** | [**List**](../Models/Event.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

