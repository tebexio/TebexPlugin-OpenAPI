# OfflineCommandsResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limited** | **bool** | True when more than 500 commands are waiting. | 

## Methods

### NewOfflineCommandsResponseMeta

`func NewOfflineCommandsResponseMeta(limited bool, ) *OfflineCommandsResponseMeta`

NewOfflineCommandsResponseMeta instantiates a new OfflineCommandsResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfflineCommandsResponseMetaWithDefaults

`func NewOfflineCommandsResponseMetaWithDefaults() *OfflineCommandsResponseMeta`

NewOfflineCommandsResponseMetaWithDefaults instantiates a new OfflineCommandsResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimited

`func (o *OfflineCommandsResponseMeta) GetLimited() bool`

GetLimited returns the Limited field if non-nil, zero value otherwise.

### GetLimitedOk

`func (o *OfflineCommandsResponseMeta) GetLimitedOk() (*bool, bool)`

GetLimitedOk returns a tuple with the Limited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimited

`func (o *OfflineCommandsResponseMeta) SetLimited(v bool)`

SetLimited sets Limited field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


