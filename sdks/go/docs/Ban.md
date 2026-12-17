# Ban

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Time** | **string** | When the ban was created (ISO 8601). | 
**Ip** | **string** |  | 
**Reason** | **string** |  | 
**User** | Pointer to [**BanUser**](BanUser.md) |  | [optional] 

## Methods

### NewBan

`func NewBan(id int64, time string, ip string, reason string, ) *Ban`

NewBan instantiates a new Ban object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBanWithDefaults

`func NewBanWithDefaults() *Ban`

NewBanWithDefaults instantiates a new Ban object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Ban) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Ban) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Ban) SetId(v int64)`

SetId sets Id field to given value.


### GetTime

`func (o *Ban) GetTime() string`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *Ban) GetTimeOk() (*string, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *Ban) SetTime(v string)`

SetTime sets Time field to given value.


### GetIp

`func (o *Ban) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *Ban) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *Ban) SetIp(v string)`

SetIp sets Ip field to given value.


### GetReason

`func (o *Ban) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *Ban) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *Ban) SetReason(v string)`

SetReason sets Reason field to given value.


### GetUser

`func (o *Ban) GetUser() BanUser`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *Ban) GetUserOk() (*BanUser, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *Ban) SetUser(v BanUser)`

SetUser sets User field to given value.

### HasUser

`func (o *Ban) HasUser() bool`

HasUser returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


