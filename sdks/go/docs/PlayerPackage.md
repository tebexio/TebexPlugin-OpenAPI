# PlayerPackage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TxnId** | **string** |  | 
**Date** | **string** | When the payment was made (ISO 8601). | 
**Quantity** | **int32** |  | 
**Package** | [**PlayerPackagePackage**](PlayerPackagePackage.md) |  | 

## Methods

### NewPlayerPackage

`func NewPlayerPackage(txnId string, date string, quantity int32, package_ PlayerPackagePackage, ) *PlayerPackage`

NewPlayerPackage instantiates a new PlayerPackage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlayerPackageWithDefaults

`func NewPlayerPackageWithDefaults() *PlayerPackage`

NewPlayerPackageWithDefaults instantiates a new PlayerPackage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTxnId

`func (o *PlayerPackage) GetTxnId() string`

GetTxnId returns the TxnId field if non-nil, zero value otherwise.

### GetTxnIdOk

`func (o *PlayerPackage) GetTxnIdOk() (*string, bool)`

GetTxnIdOk returns a tuple with the TxnId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxnId

`func (o *PlayerPackage) SetTxnId(v string)`

SetTxnId sets TxnId field to given value.


### GetDate

`func (o *PlayerPackage) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *PlayerPackage) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *PlayerPackage) SetDate(v string)`

SetDate sets Date field to given value.


### GetQuantity

`func (o *PlayerPackage) GetQuantity() int32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *PlayerPackage) GetQuantityOk() (*int32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *PlayerPackage) SetQuantity(v int32)`

SetQuantity sets Quantity field to given value.


### GetPackage

`func (o *PlayerPackage) GetPackage() PlayerPackagePackage`

GetPackage returns the Package field if non-nil, zero value otherwise.

### GetPackageOk

`func (o *PlayerPackage) GetPackageOk() (*PlayerPackagePackage, bool)`

GetPackageOk returns a tuple with the Package field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackage

`func (o *PlayerPackage) SetPackage(v PlayerPackagePackage)`

SetPackage sets Package field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


