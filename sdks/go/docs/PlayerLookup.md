# PlayerLookup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Player** | [**PlayerLookupPlayer**](PlayerLookupPlayer.md) |  | 
**BanCount** | **int32** |  | 
**ChargebackRate** | **float32** | The percentage of the player&#39;s payments that were charged back. | 
**Payments** | [**[]PlayerLookupPaymentsInner**](PlayerLookupPaymentsInner.md) |  | 
**PurchaseTotals** | **interface{}** | The total spent on completed payments, keyed by currency code (an object such as &#x60;{\&quot;GBP\&quot;: 10}&#x60;). An empty array &#x60;[]&#x60; when the player has no completed payments. | 

## Methods

### NewPlayerLookup

`func NewPlayerLookup(player PlayerLookupPlayer, banCount int32, chargebackRate float32, payments []PlayerLookupPaymentsInner, purchaseTotals interface{}, ) *PlayerLookup`

NewPlayerLookup instantiates a new PlayerLookup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlayerLookupWithDefaults

`func NewPlayerLookupWithDefaults() *PlayerLookup`

NewPlayerLookupWithDefaults instantiates a new PlayerLookup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlayer

`func (o *PlayerLookup) GetPlayer() PlayerLookupPlayer`

GetPlayer returns the Player field if non-nil, zero value otherwise.

### GetPlayerOk

`func (o *PlayerLookup) GetPlayerOk() (*PlayerLookupPlayer, bool)`

GetPlayerOk returns a tuple with the Player field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayer

`func (o *PlayerLookup) SetPlayer(v PlayerLookupPlayer)`

SetPlayer sets Player field to given value.


### GetBanCount

`func (o *PlayerLookup) GetBanCount() int32`

GetBanCount returns the BanCount field if non-nil, zero value otherwise.

### GetBanCountOk

`func (o *PlayerLookup) GetBanCountOk() (*int32, bool)`

GetBanCountOk returns a tuple with the BanCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanCount

`func (o *PlayerLookup) SetBanCount(v int32)`

SetBanCount sets BanCount field to given value.


### GetChargebackRate

`func (o *PlayerLookup) GetChargebackRate() float32`

GetChargebackRate returns the ChargebackRate field if non-nil, zero value otherwise.

### GetChargebackRateOk

`func (o *PlayerLookup) GetChargebackRateOk() (*float32, bool)`

GetChargebackRateOk returns a tuple with the ChargebackRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebackRate

`func (o *PlayerLookup) SetChargebackRate(v float32)`

SetChargebackRate sets ChargebackRate field to given value.


### GetPayments

`func (o *PlayerLookup) GetPayments() []PlayerLookupPaymentsInner`

GetPayments returns the Payments field if non-nil, zero value otherwise.

### GetPaymentsOk

`func (o *PlayerLookup) GetPaymentsOk() (*[]PlayerLookupPaymentsInner, bool)`

GetPaymentsOk returns a tuple with the Payments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayments

`func (o *PlayerLookup) SetPayments(v []PlayerLookupPaymentsInner)`

SetPayments sets Payments field to given value.


### GetPurchaseTotals

`func (o *PlayerLookup) GetPurchaseTotals() interface{}`

GetPurchaseTotals returns the PurchaseTotals field if non-nil, zero value otherwise.

### GetPurchaseTotalsOk

`func (o *PlayerLookup) GetPurchaseTotalsOk() (*interface{}, bool)`

GetPurchaseTotalsOk returns a tuple with the PurchaseTotals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchaseTotals

`func (o *PlayerLookup) SetPurchaseTotals(v interface{})`

SetPurchaseTotals sets PurchaseTotals field to given value.


### SetPurchaseTotalsNil

`func (o *PlayerLookup) SetPurchaseTotalsNil(b bool)`

 SetPurchaseTotalsNil sets the value for PurchaseTotals to be an explicit nil

### UnsetPurchaseTotals
`func (o *PlayerLookup) UnsetPurchaseTotals()`

UnsetPurchaseTotals ensures that no value is present for PurchaseTotals, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


