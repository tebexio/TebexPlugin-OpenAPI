# CreateBanRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**User** | Pointer to **string** | The player&#39;s platform ID or username. | [optional] 
**Ip** | Pointer to **string** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 

## Methods

### NewCreateBanRequest

`func NewCreateBanRequest() *CreateBanRequest`

NewCreateBanRequest instantiates a new CreateBanRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateBanRequestWithDefaults

`func NewCreateBanRequestWithDefaults() *CreateBanRequest`

NewCreateBanRequestWithDefaults instantiates a new CreateBanRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUser

`func (o *CreateBanRequest) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *CreateBanRequest) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *CreateBanRequest) SetUser(v string)`

SetUser sets User field to given value.

### HasUser

`func (o *CreateBanRequest) HasUser() bool`

HasUser returns a boolean if a field has been set.

### GetIp

`func (o *CreateBanRequest) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *CreateBanRequest) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *CreateBanRequest) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *CreateBanRequest) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetReason

`func (o *CreateBanRequest) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CreateBanRequest) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CreateBanRequest) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CreateBanRequest) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


