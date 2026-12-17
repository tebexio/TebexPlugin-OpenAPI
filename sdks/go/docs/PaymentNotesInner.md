# PaymentNotesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | **string** | &#x60;Y-m-d H:i:s&#x60; in UTC. | 
**Note** | **string** |  | 

## Methods

### NewPaymentNotesInner

`func NewPaymentNotesInner(createdAt string, note string, ) *PaymentNotesInner`

NewPaymentNotesInner instantiates a new PaymentNotesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentNotesInnerWithDefaults

`func NewPaymentNotesInnerWithDefaults() *PaymentNotesInner`

NewPaymentNotesInnerWithDefaults instantiates a new PaymentNotesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *PaymentNotesInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PaymentNotesInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PaymentNotesInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetNote

`func (o *PaymentNotesInner) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *PaymentNotesInner) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *PaymentNotesInner) SetNote(v string)`

SetNote sets Note field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


