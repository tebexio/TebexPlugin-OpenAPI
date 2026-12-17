# Currency

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Iso4217** | **string** |  | 
**Symbol** | **string** |  | 

## Methods

### NewCurrency

`func NewCurrency(iso4217 string, symbol string, ) *Currency`

NewCurrency instantiates a new Currency object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCurrencyWithDefaults

`func NewCurrencyWithDefaults() *Currency`

NewCurrencyWithDefaults instantiates a new Currency object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIso4217

`func (o *Currency) GetIso4217() string`

GetIso4217 returns the Iso4217 field if non-nil, zero value otherwise.

### GetIso4217Ok

`func (o *Currency) GetIso4217Ok() (*string, bool)`

GetIso4217Ok returns a tuple with the Iso4217 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIso4217

`func (o *Currency) SetIso4217(v string)`

SetIso4217 sets Iso4217 field to given value.


### GetSymbol

`func (o *Currency) GetSymbol() string`

GetSymbol returns the Symbol field if non-nil, zero value otherwise.

### GetSymbolOk

`func (o *Currency) GetSymbolOk() (*string, bool)`

GetSymbolOk returns a tuple with the Symbol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSymbol

`func (o *Currency) SetSymbol(v string)`

SetSymbol sets Symbol field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


