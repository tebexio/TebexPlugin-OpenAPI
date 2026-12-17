# QueueApi

All URIs are relative to *https://plugin.tebex.io*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteCommands**](QueueApi.md#deleteCommands) | **DELETE** /queue | Removes commands from the queue after they have run. |
| [**getDuePlayers**](QueueApi.md#getDuePlayers) | **GET** /queue | Gets the players who have commands waiting to run. |
| [**getOfflineCommands**](QueueApi.md#getOfflineCommands) | **GET** /queue/offline-commands | Gets commands that can run without the player being online. |
| [**getOnlineCommands**](QueueApi.md#getOnlineCommands) | **GET** /queue/online-commands/{playerId} | Gets the commands waiting for an online player. |


<a name="deleteCommands"></a>
# **deleteCommands**
> deleteCommands(DeleteCommandsRequest)

Removes commands from the queue after they have run.

    Removes the given commands so they are not returned again.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **DeleteCommandsRequest** | [**DeleteCommandsRequest**](../Models/DeleteCommandsRequest.md)|  | |

### Return type

null (empty response body)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="getDuePlayers"></a>
# **getDuePlayers**
> DuePlayersResponse getDuePlayers(from)

Gets the players who have commands waiting to run.

    Returns each player that has at least one command that needs them to be online, and whether there are offline commands to run. Call it again after &#x60;meta.next_check&#x60; seconds.  Only commands queued in the last 9 months are included, unless &#x60;from&#x60; is given.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **from** | **String**| Only include commands queued on or after this date. Any date PHP can parse. | [optional] [default to null] |

### Return type

[**DuePlayersResponse**](../Models/DuePlayersResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getOfflineCommands"></a>
# **getOfflineCommands**
> OfflineCommandsResponse getOfflineCommands()

Gets commands that can run without the player being online.

    Returns up to 500 commands. &#x60;meta.limited&#x60; is true when more are waiting; delete the ones that ran and call this again.  &#x60;player.id&#x60; is Tebex&#39;s internal player ID (a string here). &#x60;player.uuid&#x60; is the player&#39;s platform ID (a Steam64 ID, an XUID, a Minecraft UUID without dashes, ...) and is what replaces &#x60;{id}&#x60; in a command. It is null for offline-mode Minecraft stores.

### Parameters
This endpoint does not need any parameter.

### Return type

[**OfflineCommandsResponse**](../Models/OfflineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getOnlineCommands"></a>
# **getOnlineCommands**
> OnlineCommandsResponse getOnlineCommands(playerId)

Gets the commands waiting for an online player.

    Run these commands only while the player is on the server. Commands that are not deleted with &#x60;DELETE /queue&#x60; are returned again.

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **playerId** | **Long**| The player&#39;s &#x60;id&#x60; from &#x60;GET /queue&#x60;. | [default to null] |

### Return type

[**OnlineCommandsResponse**](../Models/OnlineCommandsResponse.md)

### Authorization

[TebexSecret](../README.md#TebexSecret)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

