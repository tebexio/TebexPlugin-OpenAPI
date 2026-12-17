# CommandPlayer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Tebex&#39;s internal player ID, as a string. | 
**Name** | **string** |  | 
**Uuid** | **NullableString** | The player&#39;s platform ID; replaces &#x60;{id}&#x60; in commands. Null for offline-mode Minecraft stores. | 
**Meta** | **map[string]interface{}** | Platform data about the player. Its keys depend on the game type. | 

## Methods

### NewCommandPlayer

`func NewCommandPlayer(id string, name string, uuid NullableString, meta map[string]interface{}, ) *CommandPlayer`

NewCommandPlayer instantiates a new CommandPlayer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommandPlayerWithDefaults

`func NewCommandPlayerWithDefaults() *CommandPlayer`

NewCommandPlayerWithDefaults instantiates a new CommandPlayer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CommandPlayer) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CommandPlayer) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CommandPlayer) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *CommandPlayer) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CommandPlayer) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CommandPlayer) SetName(v string)`

SetName sets Name field to given value.


### GetUuid

`func (o *CommandPlayer) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *CommandPlayer) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *CommandPlayer) SetUuid(v string)`

SetUuid sets Uuid field to given value.


### SetUuidNil

`func (o *CommandPlayer) SetUuidNil(b bool)`

 SetUuidNil sets the value for Uuid to be an explicit nil

### UnsetUuid
`func (o *CommandPlayer) UnsetUuid()`

UnsetUuid ensures that no value is present for Uuid, not even an explicit nil
### GetMeta

`func (o *CommandPlayer) GetMeta() map[string]interface{}`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CommandPlayer) GetMetaOk() (*map[string]interface{}, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CommandPlayer) SetMeta(v map[string]interface{})`

SetMeta sets Meta field to given value.


### SetMetaNil

`func (o *CommandPlayer) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *CommandPlayer) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


