# PackagesApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getPackage**](PackagesApi.md#getPackage) | **GET** /package/{packageId} | Gets a package. |
| [**getPackages**](PackagesApi.md#getPackages) | **GET** /packages | Gets all of the webstore&#39;s packages. |
| [**updatePackage**](PackagesApi.md#updatePackage) | **PUT** /package/{packageId} | Updates a package&#39;s name, price or disabled state. |


<a id="getPackage"></a>
# **getPackage**
> ModelPackage getPackage(packageId)

Gets a package.

An unknown package returns &#x60;400&#x60; (\&quot;Unable to find a package with that ID\&quot;), not &#x60;404&#x60;.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PackagesApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PackagesApi apiInstance = new PackagesApi(defaultClient);
    Long packageId = 6276316L; // Long | The package ID.
    try {
      ModelPackage result = apiInstance.getPackage(packageId);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PackagesApi#getPackage");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **packageId** | **Long**| The package ID. | |

### Return type

[**ModelPackage**](ModelPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The package. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="getPackages"></a>
# **getPackages**
> List&lt;ModelPackage&gt; getPackages(verbose)

Gets all of the webstore&#39;s packages.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PackagesApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PackagesApi apiInstance = new PackagesApi(defaultClient);
    Boolean verbose = true; // Boolean | When present (with any value), each package includes its `description`.
    try {
      List<ModelPackage> result = apiInstance.getPackages(verbose);
      System.out.println(result);
    } catch (ApiException e) {
      System.err.println("Exception when calling PackagesApi#getPackages");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **verbose** | **Boolean**| When present (with any value), each package includes its &#x60;description&#x60;. | [optional] |

### Return type

[**List&lt;ModelPackage&gt;**](ModelPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The packages. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

<a id="updatePackage"></a>
# **updatePackage**
> updatePackage(packageId, updatePackageRequest)

Updates a package&#39;s name, price or disabled state.

Only the fields that are sent are changed. A package locked by Tebex compliance cannot be enabled. The change is recorded in the store&#39;s security log.

### Example
```java
// Import classes:
import TebexPlugin.ApiClient;
import TebexPlugin.ApiException;
import TebexPlugin.Configuration;
import TebexPlugin.auth.*;
import TebexPlugin.models.*;
import TebexPlugin.PackagesApi;

public class Example {
  public static void main(String[] args) {
    ApiClient defaultClient = Configuration.getDefaultApiClient();
    defaultClient.setBasePath("https://plugin.tebex.io");
    
    // Configure API key authorization: TebexSecret
    ApiKeyAuth TebexSecret = (ApiKeyAuth) defaultClient.getAuthentication("TebexSecret");
    TebexSecret.setApiKey("YOUR API KEY");
    // Uncomment the following line to set a prefix for the API key, e.g. "Token" (defaults to null)
    //TebexSecret.setApiKeyPrefix("Token");

    PackagesApi apiInstance = new PackagesApi(defaultClient);
    Long packageId = 6276316L; // Long | The package ID.
    UpdatePackageRequest updatePackageRequest = new UpdatePackageRequest(); // UpdatePackageRequest | 
    try {
      apiInstance.updatePackage(packageId, updatePackageRequest);
    } catch (ApiException e) {
      System.err.println("Exception when calling PackagesApi#updatePackage");
      System.err.println("Status code: " + e.getCode());
      System.err.println("Reason: " + e.getResponseBody());
      System.err.println("Response headers: " + e.getResponseHeaders());
      e.printStackTrace();
    }
  }
}
```

### Parameters

| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **packageId** | **Long**| The package ID. | |
| **updatePackageRequest** | [**UpdatePackageRequest**](UpdatePackageRequest.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | The package was updated. The response body is empty. |  -  |
| **400** | The request was not valid. |  -  |
| **403** | The secret key is missing or unknown, or the webstore has been deleted. |  -  |

