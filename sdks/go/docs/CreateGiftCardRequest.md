# CreateGiftCardRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | **float32** |  | 
**Note** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **string** | When the gift card expires. Any date PHP can parse; dates in the past are ignored. | [optional] 

## Methods

### NewCreateGiftCardRequest

`func NewCreateGiftCardRequest(amount float32, ) *CreateGiftCardRequest`

NewCreateGiftCardRequest instantiates a new CreateGiftCardRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateGiftCardRequestWithDefaults

`func NewCreateGiftCardRequestWithDefaults() *CreateGiftCardRequest`

NewCreateGiftCardRequestWithDefaults instantiates a new CreateGiftCardRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *CreateGiftCardRequest) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *CreateGiftCardRequest) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *CreateGiftCardRequest) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### GetNote

`func (o *CreateGiftCardRequest) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CreateGiftCardRequest) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CreateGiftCardRequest) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *CreateGiftCardRequest) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetExpiresAt

`func (o *CreateGiftCardRequest) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *CreateGiftCardRequest) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *CreateGiftCardRequest) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *CreateGiftCardRequest) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


