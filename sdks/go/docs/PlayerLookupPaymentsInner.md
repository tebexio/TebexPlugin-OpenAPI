# PlayerLookupPaymentsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TxnId** | **string** |  | 
**Time** | **int64** | Unix timestamp. | 
**Price** | **float32** |  | 
**Currency** | **string** |  | 
**Status** | **int32** | The payment status ID (1 is Complete). | 

## Methods

### NewPlayerLookupPaymentsInner

`func NewPlayerLookupPaymentsInner(txnId string, time int64, price float32, currency string, status int32, ) *PlayerLookupPaymentsInner`

NewPlayerLookupPaymentsInner instantiates a new PlayerLookupPaymentsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlayerLookupPaymentsInnerWithDefaults

`func NewPlayerLookupPaymentsInnerWithDefaults() *PlayerLookupPaymentsInner`

NewPlayerLookupPaymentsInnerWithDefaults instantiates a new PlayerLookupPaymentsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTxnId

`func (o *PlayerLookupPaymentsInner) GetTxnId() string`

GetTxnId returns the TxnId field if non-nil, zero value otherwise.

### GetTxnIdOk

`func (o *PlayerLookupPaymentsInner) GetTxnIdOk() (*string, bool)`

GetTxnIdOk returns a tuple with the TxnId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxnId

`func (o *PlayerLookupPaymentsInner) SetTxnId(v string)`

SetTxnId sets TxnId field to given value.


### GetTime

`func (o *PlayerLookupPaymentsInner) GetTime() int64`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *PlayerLookupPaymentsInner) GetTimeOk() (*int64, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *PlayerLookupPaymentsInner) SetTime(v int64)`

SetTime sets Time field to given value.


### GetPrice

`func (o *PlayerLookupPaymentsInner) GetPrice() float32`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *PlayerLookupPaymentsInner) GetPriceOk() (*float32, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *PlayerLookupPaymentsInner) SetPrice(v float32)`

SetPrice sets Price field to given value.


### GetCurrency

`func (o *PlayerLookupPaymentsInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *PlayerLookupPaymentsInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *PlayerLookupPaymentsInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetStatus

`func (o *PlayerLookupPaymentsInner) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PlayerLookupPaymentsInner) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PlayerLookupPaymentsInner) SetStatus(v int32)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


