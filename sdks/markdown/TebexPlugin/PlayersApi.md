# PlayersApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getPlayerLookup**](PlayersApi.md#getPlayerLookup) | **GET** /user/{player} | Looks up a player&#39;s purchase history and bans. |
| [**getPlayerPackages**](PlayersApi.md#getPlayerPackages) | **GET** /player/{playerId}/packages | Gets the packages a player owns. |


<a name="getPlayerLookup"></a>
# **getPlayerLookup**
> PlayerLookup getPlayerLookup(player)

Looks up a player&#39;s purchase history and bans.

    Accepts a platform ID or a username. Needs the webstore to be on the Plus plan; otherwise returns &#x60;400&#x60;.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **player** | **String**| The player&#39;s platform ID or username. | [default to null] |

### Return type

[**PlayerLookup**](../Models/PlayerLookup.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getPlayerPackages"></a>
# **getPlayerPackages**
> List getPlayerPackages(playerId, package)

Gets the packages a player owns.

    Returns the packages from the player&#39;s completed payments, including packages gifted to them, that have not expired.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **playerId** | **String**| The player&#39;s platform ID. | [default to null] |
| **package** | **String**| Comma-separated package IDs. Only these packages are returned. | [optional] [default to null] |

### Return type

[**List**](../Models/PlayerPackage.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

