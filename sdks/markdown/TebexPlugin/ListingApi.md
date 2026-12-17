# ListingApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getListing**](ListingApi.md#getListing) | **GET** /listing | Gets the categories and packages for the in-game store. |


<a name="getListing"></a>
# **getListing**
> ListingResponse getListing()

Gets the categories and packages for the in-game store.

    Returns the store&#39;s top-level categories with their subcategories and packages, with any active sale discounts applied. Restricted categories, disabled packages, unpublished packages and categories with no packages are left out. When the store filters packages by server, only this server&#39;s packages are included.

### Parameters
This endpoint does not need any parameter.

### Return type

[**ListingResponse**](../Models/ListingResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

