# Sale

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Name** | **string** |  | 
**Effective** | [**SaleEffective**](SaleEffective.md) |  | 
**Discount** | [**SaleDiscount**](SaleDiscount.md) |  | 
**Start** | **int64** | Unix timestamp. | 
**Expire** | **int64** | Unix timestamp. | 
**Order** | **int32** |  | 

## Methods

### NewSale

`func NewSale(id int64, name string, effective SaleEffective, discount SaleDiscount, start int64, expire int64, order int32, ) *Sale`

NewSale instantiates a new Sale object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSaleWithDefaults

`func NewSaleWithDefaults() *Sale`

NewSaleWithDefaults instantiates a new Sale object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Sale) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Sale) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Sale) SetId(v int64)`

SetId sets Id field to given value.


### GetName

`func (o *Sale) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Sale) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Sale) SetName(v string)`

SetName sets Name field to given value.


### GetEffective

`func (o *Sale) GetEffective() SaleEffective`

GetEffective returns the Effective field if non-nil, zero value otherwise.

### GetEffectiveOk

`func (o *Sale) GetEffectiveOk() (*SaleEffective, bool)`

GetEffectiveOk returns a tuple with the Effective field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffective

`func (o *Sale) SetEffective(v SaleEffective)`

SetEffective sets Effective field to given value.


### GetDiscount

`func (o *Sale) GetDiscount() SaleDiscount`

GetDiscount returns the Discount field if non-nil, zero value otherwise.

### GetDiscountOk

`func (o *Sale) GetDiscountOk() (*SaleDiscount, bool)`

GetDiscountOk returns a tuple with the Discount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscount

`func (o *Sale) SetDiscount(v SaleDiscount)`

SetDiscount sets Discount field to given value.


### GetStart

`func (o *Sale) GetStart() int64`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *Sale) GetStartOk() (*int64, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *Sale) SetStart(v int64)`

SetStart sets Start field to given value.


### GetExpire

`func (o *Sale) GetExpire() int64`

GetExpire returns the Expire field if non-nil, zero value otherwise.

### GetExpireOk

`func (o *Sale) GetExpireOk() (*int64, bool)`

GetExpireOk returns a tuple with the Expire field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpire

`func (o *Sale) SetExpire(v int64)`

SetExpire sets Expire field to given value.


### GetOrder

`func (o *Sale) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *Sale) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *Sale) SetOrder(v int32)`

SetOrder sets Order field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


