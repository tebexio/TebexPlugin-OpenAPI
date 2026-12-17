# TebexPluginApi.PackagesApi

All URIs are relative to *https://plugin.tebex.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getPackage**](PackagesApi.md#getPackage) | **GET** /package/{packageId} | Gets a package.
[**getPackages**](PackagesApi.md#getPackages) | **GET** /packages | Gets all of the webstore&#39;s packages.
[**updatePackage**](PackagesApi.md#updatePackage) | **PUT** /package/{packageId} | Updates a package&#39;s name, price or disabled state.



## getPackage

> Package getPackage(packageId)

Gets a package.

An unknown package returns &#x60;400&#x60; (\&quot;Unable to find a package with that ID\&quot;), not &#x60;404&#x60;.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PackagesApi();
let packageId = 6276316; // Number | The package ID.
apiInstance.getPackage(packageId, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **packageId** | **Number**| The package ID. | 

### Return type

[**Package**](Package.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## getPackages

> [Package] getPackages(opts)

Gets all of the webstore&#39;s packages.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PackagesApi();
let opts = {
  'verbose': true // Boolean | When present (with any value), each package includes its `description`.
};
apiInstance.getPackages(opts, (error, data, response) => {
  if (error) {
    console.error(error);
  } else {
    console.log('API called successfully. Returned data: ' + data);
  }
});
```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **verbose** | **Boolean**| When present (with any value), each package includes its &#x60;description&#x60;. | [optional] 

### Return type

[**[Package]**](Package.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## updatePackage

> updatePackage(packageId, updatePackageRequest)

Updates a package&#39;s name, price or disabled state.

Only the fields that are sent are changed. A package locked by Tebex compliance cannot be enabled. The change is recorded in the store&#39;s security log.

### Example

```javascript
import TebexPluginApi from 'tebex_plugin_api';
let defaultClient = TebexPluginApi.ApiClient.instance;
// Configure API key authorization: TebexSecret
let TebexSecret = defaultClient.authentications['TebexSecret'];
TebexSecret.apiKey = 'YOUR API KEY';
// Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
//TebexSecret.apiKeyPrefix = 'Token';

let apiInstance = new TebexPluginApi.PackagesApi();
let packageId = 6276316; // Number | The package ID.
let updatePackageRequest = new TebexPluginApi.UpdatePackageRequest(); // UpdatePackageRequest | 
apiInstance.updatePackage(packageId, updatePackageRequest, (error, data, response) => {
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
 **packageId** | **Number**| The package ID. | 
 **updatePackageRequest** | [**UpdatePackageRequest**](UpdatePackageRequest.md)|  | 

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

