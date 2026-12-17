# CreatePaymentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsernameId** | Pointer to **string** | The player&#39;s platform ID. Takes priority over &#x60;ign&#x60;. | [optional] 
**Ign** | Pointer to **string** | The player&#39;s username. | [optional] 
**Price** | **float32** | The amount the player paid. | 
**Packages** | [**[]CreatePaymentRequestPackagesInner**](CreatePaymentRequestPackagesInner.md) |  | 
**Note** | Pointer to **string** | A note to add to the payment. | [optional] 

## Methods

### NewCreatePaymentRequest

`func NewCreatePaymentRequest(price float32, packages []CreatePaymentRequestPackagesInner, ) *CreatePaymentRequest`

NewCreatePaymentRequest instantiates a new CreatePaymentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePaymentRequestWithDefaults

`func NewCreatePaymentRequestWithDefaults() *CreatePaymentRequest`

NewCreatePaymentRequestWithDefaults instantiates a new CreatePaymentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsernameId

`func (o *CreatePaymentRequest) GetUsernameId() string`

GetUsernameId returns the UsernameId field if non-nil, zero value otherwise.

### GetUsernameIdOk

`func (o *CreatePaymentRequest) GetUsernameIdOk() (*string, bool)`

GetUsernameIdOk returns a tuple with the UsernameId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsernameId

`func (o *CreatePaymentRequest) SetUsernameId(v string)`

SetUsernameId sets UsernameId field to given value.

### HasUsernameId

`func (o *CreatePaymentRequest) HasUsernameId() bool`

HasUsernameId returns a boolean if a field has been set.

### GetIgn

`func (o *CreatePaymentRequest) GetIgn() string`

GetIgn returns the Ign field if non-nil, zero value otherwise.

### GetIgnOk

`func (o *CreatePaymentRequest) GetIgnOk() (*string, bool)`

GetIgnOk returns a tuple with the Ign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIgn

`func (o *CreatePaymentRequest) SetIgn(v string)`

SetIgn sets Ign field to given value.

### HasIgn

`func (o *CreatePaymentRequest) HasIgn() bool`

HasIgn returns a boolean if a field has been set.

### GetPrice

`func (o *CreatePaymentRequest) GetPrice() float32`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *CreatePaymentRequest) GetPriceOk() (*float32, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *CreatePaymentRequest) SetPrice(v float32)`

SetPrice sets Price field to given value.


### GetPackages

`func (o *CreatePaymentRequest) GetPackages() []CreatePaymentRequestPackagesInner`

GetPackages returns the Packages field if non-nil, zero value otherwise.

### GetPackagesOk

`func (o *CreatePaymentRequest) GetPackagesOk() (*[]CreatePaymentRequestPackagesInner, bool)`

GetPackagesOk returns a tuple with the Packages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackages

`func (o *CreatePaymentRequest) SetPackages(v []CreatePaymentRequestPackagesInner)`

SetPackages sets Packages field to given value.


### GetNote

`func (o *CreatePaymentRequest) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CreatePaymentRequest) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CreatePaymentRequest) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *CreatePaymentRequest) HasNote() bool`

HasNote returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


