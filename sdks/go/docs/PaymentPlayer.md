# PaymentPlayer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** | Tebex&#39;s internal player ID, or 0 when the payment has no player. | 
**Name** | **string** |  | 
**Uuid** | **NullableString** | The player&#39;s platform ID. | 

## Methods

### NewPaymentPlayer

`func NewPaymentPlayer(id int64, name string, uuid NullableString, ) *PaymentPlayer`

NewPaymentPlayer instantiates a new PaymentPlayer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentPlayerWithDefaults

`func NewPaymentPlayerWithDefaults() *PaymentPlayer`

NewPaymentPlayerWithDefaults instantiates a new PaymentPlayer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PaymentPlayer) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PaymentPlayer) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PaymentPlayer) SetId(v int64)`

SetId sets Id field to given value.


### GetName

`func (o *PaymentPlayer) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PaymentPlayer) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PaymentPlayer) SetName(v string)`

SetName sets Name field to given value.


### GetUuid

`func (o *PaymentPlayer) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *PaymentPlayer) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *PaymentPlayer) SetUuid(v string)`

SetUuid sets Uuid field to given value.


### SetUuidNil

`func (o *PaymentPlayer) SetUuidNil(b bool)`

 SetUuidNil sets the value for Uuid to be an explicit nil

### UnsetUuid
`func (o *PaymentPlayer) UnsetUuid()`

UnsetUuid ensures that no value is present for Uuid, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


