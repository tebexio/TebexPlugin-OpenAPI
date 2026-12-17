# OnlineCommandsResponsePlayer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The player&#39;s platform ID (not the internal ID used in the path). | 
**Username** | **string** |  | 
**Meta** | **map[string]interface{}** | Platform data about the player. Its keys depend on the game type. | 

## Methods

### NewOnlineCommandsResponsePlayer

`func NewOnlineCommandsResponsePlayer(id string, username string, meta map[string]interface{}, ) *OnlineCommandsResponsePlayer`

NewOnlineCommandsResponsePlayer instantiates a new OnlineCommandsResponsePlayer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnlineCommandsResponsePlayerWithDefaults

`func NewOnlineCommandsResponsePlayerWithDefaults() *OnlineCommandsResponsePlayer`

NewOnlineCommandsResponsePlayerWithDefaults instantiates a new OnlineCommandsResponsePlayer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OnlineCommandsResponsePlayer) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OnlineCommandsResponsePlayer) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OnlineCommandsResponsePlayer) SetId(v string)`

SetId sets Id field to given value.


### GetUsername

`func (o *OnlineCommandsResponsePlayer) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *OnlineCommandsResponsePlayer) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *OnlineCommandsResponsePlayer) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetMeta

`func (o *OnlineCommandsResponsePlayer) GetMeta() map[string]interface{}`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *OnlineCommandsResponsePlayer) GetMetaOk() (*map[string]interface{}, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *OnlineCommandsResponsePlayer) SetMeta(v map[string]interface{})`

SetMeta sets Meta field to given value.


### SetMetaNil

`func (o *OnlineCommandsResponsePlayer) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *OnlineCommandsResponsePlayer) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


