# UpdatePackageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Price** | Pointer to **float32** |  | [optional] 
**Disabled** | Pointer to **bool** |  | [optional] 

## Methods

### NewUpdatePackageRequest

`func NewUpdatePackageRequest() *UpdatePackageRequest`

NewUpdatePackageRequest instantiates a new UpdatePackageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdatePackageRequestWithDefaults

`func NewUpdatePackageRequestWithDefaults() *UpdatePackageRequest`

NewUpdatePackageRequestWithDefaults instantiates a new UpdatePackageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *UpdatePackageRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdatePackageRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdatePackageRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdatePackageRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPrice

`func (o *UpdatePackageRequest) GetPrice() float32`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *UpdatePackageRequest) GetPriceOk() (*float32, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *UpdatePackageRequest) SetPrice(v float32)`

SetPrice sets Price field to given value.

### HasPrice

`func (o *UpdatePackageRequest) HasPrice() bool`

HasPrice returns a boolean if a field has been set.

### GetDisabled

`func (o *UpdatePackageRequest) GetDisabled() bool`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *UpdatePackageRequest) GetDisabledOk() (*bool, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *UpdatePackageRequest) SetDisabled(v bool)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *UpdatePackageRequest) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


