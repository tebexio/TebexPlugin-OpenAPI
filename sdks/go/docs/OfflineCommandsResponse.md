# OfflineCommandsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Meta** | [**OfflineCommandsResponseMeta**](OfflineCommandsResponseMeta.md) |  | 
**Commands** | [**[]OfflineCommand**](OfflineCommand.md) |  | 

## Methods

### NewOfflineCommandsResponse

`func NewOfflineCommandsResponse(meta OfflineCommandsResponseMeta, commands []OfflineCommand, ) *OfflineCommandsResponse`

NewOfflineCommandsResponse instantiates a new OfflineCommandsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfflineCommandsResponseWithDefaults

`func NewOfflineCommandsResponseWithDefaults() *OfflineCommandsResponse`

NewOfflineCommandsResponseWithDefaults instantiates a new OfflineCommandsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMeta

`func (o *OfflineCommandsResponse) GetMeta() OfflineCommandsResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *OfflineCommandsResponse) GetMetaOk() (*OfflineCommandsResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *OfflineCommandsResponse) SetMeta(v OfflineCommandsResponseMeta)`

SetMeta sets Meta field to given value.


### GetCommands

`func (o *OfflineCommandsResponse) GetCommands() []OfflineCommand`

GetCommands returns the Commands field if non-nil, zero value otherwise.

### GetCommandsOk

`func (o *OfflineCommandsResponse) GetCommandsOk() (*[]OfflineCommand, bool)`

GetCommandsOk returns a tuple with the Commands field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommands

`func (o *OfflineCommandsResponse) SetCommands(v []OfflineCommand)`

SetCommands sets Commands field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


