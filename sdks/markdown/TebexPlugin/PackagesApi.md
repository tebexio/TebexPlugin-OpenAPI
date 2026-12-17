# PackagesApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getPackage**](PackagesApi.md#getPackage) | **GET** /package/{packageId} | Gets a package. |
| [**getPackages**](PackagesApi.md#getPackages) | **GET** /packages | Gets all of the webstore&#39;s packages. |
| [**updatePackage**](PackagesApi.md#updatePackage) | **PUT** /package/{packageId} | Updates a package&#39;s name, price or disabled state. |


<a name="getPackage"></a>
# **getPackage**
> Package getPackage(packageId)

Gets a package.

    An unknown package returns &#x60;400&#x60; (\&quot;Unable to find a package with that ID\&quot;), not &#x60;404&#x60;.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **packageId** | **Long**| The package ID. | [default to null] |

### Return type

[**Package**](../Models/Package.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getPackages"></a>
# **getPackages**
> List getPackages(verbose)

Gets all of the webstore&#39;s packages.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **verbose** | **Boolean**| When present (with any value), each package includes its &#x60;description&#x60;. | [optional] [default to null] |

### Return type

[**List**](../Models/Package.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="updatePackage"></a>
# **updatePackage**
> updatePackage(packageId, UpdatePackageRequest)

Updates a package&#39;s name, price or disabled state.

    Only the fields that are sent are changed. A package locked by Tebex compliance cannot be enabled. The change is recorded in the store&#39;s security log.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **packageId** | **Long**| The package ID. | [default to null] |
| **UpdatePackageRequest** | [**UpdatePackageRequest**](../Models/UpdatePackageRequest.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

