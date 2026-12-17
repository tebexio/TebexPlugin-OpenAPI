# DuePlayer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** | Tebex&#39;s internal player ID. Pass it to &#x60;GET /queue/online-commands/{playerId}&#x60;. | 
**Name** | **string** |  | 
**Uuid** | **NullableString** | The player&#39;s platform ID. Null for offline-mode Minecraft stores. | 

## Methods

### NewDuePlayer

`func NewDuePlayer(id int64, name string, uuid NullableString, ) *DuePlayer`

NewDuePlayer instantiates a new DuePlayer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDuePlayerWithDefaults

`func NewDuePlayerWithDefaults() *DuePlayer`

NewDuePlayerWithDefaults instantiates a new DuePlayer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DuePlayer) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DuePlayer) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DuePlayer) SetId(v int64)`

SetId sets Id field to given value.


### GetName

`func (o *DuePlayer) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DuePlayer) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DuePlayer) SetName(v string)`

SetName sets Name field to given value.


### GetUuid

`func (o *DuePlayer) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *DuePlayer) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *DuePlayer) SetUuid(v string)`

SetUuid sets Uuid field to given value.


### SetUuidNil

`func (o *DuePlayer) SetUuidNil(b bool)`

 SetUuidNil sets the value for Uuid to be an explicit nil

### UnsetUuid
`func (o *DuePlayer) UnsetUuid()`

UnsetUuid ensures that no value is present for Uuid, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


