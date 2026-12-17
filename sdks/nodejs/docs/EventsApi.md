# TebexPluginApi.EventsApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**sendEvents**](EventsApi.md#sendEvents) | **POST** /events | Reports player events, such as joins.



## sendEvents

> sendEvents(event)

Reports player events, such as joins.

Send up to 1000 events at once. Only &#x60;server.join&#x60; events are stored; other event types are accepted and dropped.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.EventsApi();
let event = [new TebexPluginApi.Event()]; // [Event] | 
apiInstance.sendEvents(event, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully.');
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **event** | [**[Event]**](Event.md)|  | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

