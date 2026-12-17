# OnlineCommandConditions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Delay** | **int32** | Seconds to wait before running the command. | 
**Slots** | **int32** | Free inventory slots the player needs before the command runs. | 

## Methods

### NewOnlineCommandConditions

`func NewOnlineCommandConditions(delay int32, slots int32, ) *OnlineCommandConditions`

NewOnlineCommandConditions instantiates a new OnlineCommandConditions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnlineCommandConditionsWithDefaults

`func NewOnlineCommandConditionsWithDefaults() *OnlineCommandConditions`

NewOnlineCommandConditionsWithDefaults instantiates a new OnlineCommandConditions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDelay

`func (o *OnlineCommandConditions) GetDelay() int32`

GetDelay returns the Delay field if non-nil, zero value otherwise.

### GetDelayOk

`func (o *OnlineCommandConditions) GetDelayOk() (*int32, bool)`

GetDelayOk returns a tuple with the Delay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelay

`func (o *OnlineCommandConditions) SetDelay(v int32)`

SetDelay sets Delay field to given value.


### GetSlots

`func (o *OnlineCommandConditions) GetSlots() int32`

GetSlots returns the Slots field if non-nil, zero value otherwise.

### GetSlotsOk

`func (o *OnlineCommandConditions) GetSlotsOk() (*int32, bool)`

GetSlotsOk returns a tuple with the Slots field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlots

`func (o *OnlineCommandConditions) SetSlots(v int32)`

SetSlots sets Slots field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


