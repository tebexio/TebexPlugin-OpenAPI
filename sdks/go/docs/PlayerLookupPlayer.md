# PlayerLookupPlayer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The player&#39;s platform ID. | 
**Username** | **string** |  | 
**Meta** | **string** | Platform data about the player, as a JSON-encoded string. | 
**PluginUsernameId** | **int64** | Tebex&#39;s internal player ID. | 

## Methods

### NewPlayerLookupPlayer

`func NewPlayerLookupPlayer(id string, username string, meta string, pluginUsernameId int64, ) *PlayerLookupPlayer`

NewPlayerLookupPlayer instantiates a new PlayerLookupPlayer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlayerLookupPlayerWithDefaults

`func NewPlayerLookupPlayerWithDefaults() *PlayerLookupPlayer`

NewPlayerLookupPlayerWithDefaults instantiates a new PlayerLookupPlayer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PlayerLookupPlayer) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PlayerLookupPlayer) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PlayerLookupPlayer) SetId(v string)`

SetId sets Id field to given value.


### GetUsername

`func (o *PlayerLookupPlayer) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *PlayerLookupPlayer) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *PlayerLookupPlayer) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetMeta

`func (o *PlayerLookupPlayer) GetMeta() string`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *PlayerLookupPlayer) GetMetaOk() (*string, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *PlayerLookupPlayer) SetMeta(v string)`

SetMeta sets Meta field to given value.


### GetPluginUsernameId

`func (o *PlayerLookupPlayer) GetPluginUsernameId() int64`

GetPluginUsernameId returns the PluginUsernameId field if non-nil, zero value otherwise.

### GetPluginUsernameIdOk

`func (o *PlayerLookupPlayer) GetPluginUsernameIdOk() (*int64, bool)`

GetPluginUsernameIdOk returns a tuple with the PluginUsernameId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginUsernameId

`func (o *PlayerLookupPlayer) SetPluginUsernameId(v int64)`

SetPluginUsernameId sets PluginUsernameId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


