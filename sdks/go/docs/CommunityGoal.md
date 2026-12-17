# CommunityGoal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**CreatedAt** | **string** | &#x60;Y-m-d H:i:s&#x60;. | 
**UpdatedAt** | **string** | &#x60;Y-m-d H:i:s&#x60;. | 
**Account** | **int64** | The webstore ID. | 
**Name** | **string** |  | 
**Description** | **string** |  | 
**Image** | **NullableString** | The image file name, or null. | 
**Target** | **string** | The goal amount, as a decimal string. | 
**Current** | **string** | The amount raised so far, as a decimal string. | 
**Repeatable** | **int32** | 1 when the goal starts again once reached, otherwise 0. | 
**LastAchieved** | **NullableString** | When the goal was last reached (&#x60;Y-m-d H:i:s&#x60;), or null. | 
**TimesAchieved** | **int32** |  | 
**Status** | **string** |  | 
**Sale** | **int64** | The sale started when the goal is reached, or 0. | 

## Methods

### NewCommunityGoal

`func NewCommunityGoal(id int64, createdAt string, updatedAt string, account int64, name string, description string, image NullableString, target string, current string, repeatable int32, lastAchieved NullableString, timesAchieved int32, status string, sale int64, ) *CommunityGoal`

NewCommunityGoal instantiates a new CommunityGoal object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommunityGoalWithDefaults

`func NewCommunityGoalWithDefaults() *CommunityGoal`

NewCommunityGoalWithDefaults instantiates a new CommunityGoal object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CommunityGoal) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CommunityGoal) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CommunityGoal) SetId(v int64)`

SetId sets Id field to given value.


### GetCreatedAt

`func (o *CommunityGoal) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *CommunityGoal) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *CommunityGoal) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *CommunityGoal) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CommunityGoal) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CommunityGoal) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetAccount

`func (o *CommunityGoal) GetAccount() int64`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *CommunityGoal) GetAccountOk() (*int64, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *CommunityGoal) SetAccount(v int64)`

SetAccount sets Account field to given value.


### GetName

`func (o *CommunityGoal) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CommunityGoal) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CommunityGoal) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *CommunityGoal) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CommunityGoal) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CommunityGoal) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetImage

`func (o *CommunityGoal) GetImage() string`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *CommunityGoal) GetImageOk() (*string, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *CommunityGoal) SetImage(v string)`

SetImage sets Image field to given value.


### SetImageNil

`func (o *CommunityGoal) SetImageNil(b bool)`

 SetImageNil sets the value for Image to be an explicit nil

### UnsetImage
`func (o *CommunityGoal) UnsetImage()`

UnsetImage ensures that no value is present for Image, not even an explicit nil
### GetTarget

`func (o *CommunityGoal) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *CommunityGoal) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *CommunityGoal) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetCurrent

`func (o *CommunityGoal) GetCurrent() string`

GetCurrent returns the Current field if non-nil, zero value otherwise.

### GetCurrentOk

`func (o *CommunityGoal) GetCurrentOk() (*string, bool)`

GetCurrentOk returns a tuple with the Current field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrent

`func (o *CommunityGoal) SetCurrent(v string)`

SetCurrent sets Current field to given value.


### GetRepeatable

`func (o *CommunityGoal) GetRepeatable() int32`

GetRepeatable returns the Repeatable field if non-nil, zero value otherwise.

### GetRepeatableOk

`func (o *CommunityGoal) GetRepeatableOk() (*int32, bool)`

GetRepeatableOk returns a tuple with the Repeatable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatable

`func (o *CommunityGoal) SetRepeatable(v int32)`

SetRepeatable sets Repeatable field to given value.


### GetLastAchieved

`func (o *CommunityGoal) GetLastAchieved() string`

GetLastAchieved returns the LastAchieved field if non-nil, zero value otherwise.

### GetLastAchievedOk

`func (o *CommunityGoal) GetLastAchievedOk() (*string, bool)`

GetLastAchievedOk returns a tuple with the LastAchieved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAchieved

`func (o *CommunityGoal) SetLastAchieved(v string)`

SetLastAchieved sets LastAchieved field to given value.


### SetLastAchievedNil

`func (o *CommunityGoal) SetLastAchievedNil(b bool)`

 SetLastAchievedNil sets the value for LastAchieved to be an explicit nil

### UnsetLastAchieved
`func (o *CommunityGoal) UnsetLastAchieved()`

UnsetLastAchieved ensures that no value is present for LastAchieved, not even an explicit nil
### GetTimesAchieved

`func (o *CommunityGoal) GetTimesAchieved() int32`

GetTimesAchieved returns the TimesAchieved field if non-nil, zero value otherwise.

### GetTimesAchievedOk

`func (o *CommunityGoal) GetTimesAchievedOk() (*int32, bool)`

GetTimesAchievedOk returns a tuple with the TimesAchieved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimesAchieved

`func (o *CommunityGoal) SetTimesAchieved(v int32)`

SetTimesAchieved sets TimesAchieved field to given value.


### GetStatus

`func (o *CommunityGoal) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CommunityGoal) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CommunityGoal) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetSale

`func (o *CommunityGoal) GetSale() int64`

GetSale returns the Sale field if non-nil, zero value otherwise.

### GetSaleOk

`func (o *CommunityGoal) GetSaleOk() (*int64, bool)`

GetSaleOk returns a tuple with the Sale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSale

`func (o *CommunityGoal) SetSale(v int64)`

SetSale sets Sale field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


