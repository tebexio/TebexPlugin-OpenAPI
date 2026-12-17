# Coupon

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Code** | **string** |  | 
**Effective** | [**CouponEffective**](CouponEffective.md) |  | 
**Discount** | [**CouponDiscount**](CouponDiscount.md) |  | 
**Expire** | [**CouponExpire**](CouponExpire.md) |  | 
**BasketType** | **string** |  | 
**StartDate** | **string** | When the coupon starts (ISO 8601). | 
**UserLimit** | **int32** | How many times one player can use the coupon. 0 for no limit. | 
**Minimum** | **float32** | The minimum basket value. | 
**Username** | **string** | The only player who can use the coupon, or an empty string. | 
**Note** | **string** |  | 

## Methods

### NewCoupon

`func NewCoupon(id int64, code string, effective CouponEffective, discount CouponDiscount, expire CouponExpire, basketType string, startDate string, userLimit int32, minimum float32, username string, note string, ) *Coupon`

NewCoupon instantiates a new Coupon object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCouponWithDefaults

`func NewCouponWithDefaults() *Coupon`

NewCouponWithDefaults instantiates a new Coupon object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Coupon) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Coupon) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Coupon) SetId(v int64)`

SetId sets Id field to given value.


### GetCode

`func (o *Coupon) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *Coupon) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *Coupon) SetCode(v string)`

SetCode sets Code field to given value.


### GetEffective

`func (o *Coupon) GetEffective() CouponEffective`

GetEffective returns the Effective field if non-nil, zero value otherwise.

### GetEffectiveOk

`func (o *Coupon) GetEffectiveOk() (*CouponEffective, bool)`

GetEffectiveOk returns a tuple with the Effective field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffective

`func (o *Coupon) SetEffective(v CouponEffective)`

SetEffective sets Effective field to given value.


### GetDiscount

`func (o *Coupon) GetDiscount() CouponDiscount`

GetDiscount returns the Discount field if non-nil, zero value otherwise.

### GetDiscountOk

`func (o *Coupon) GetDiscountOk() (*CouponDiscount, bool)`

GetDiscountOk returns a tuple with the Discount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscount

`func (o *Coupon) SetDiscount(v CouponDiscount)`

SetDiscount sets Discount field to given value.


### GetExpire

`func (o *Coupon) GetExpire() CouponExpire`

GetExpire returns the Expire field if non-nil, zero value otherwise.

### GetExpireOk

`func (o *Coupon) GetExpireOk() (*CouponExpire, bool)`

GetExpireOk returns a tuple with the Expire field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpire

`func (o *Coupon) SetExpire(v CouponExpire)`

SetExpire sets Expire field to given value.


### GetBasketType

`func (o *Coupon) GetBasketType() string`

GetBasketType returns the BasketType field if non-nil, zero value otherwise.

### GetBasketTypeOk

`func (o *Coupon) GetBasketTypeOk() (*string, bool)`

GetBasketTypeOk returns a tuple with the BasketType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasketType

`func (o *Coupon) SetBasketType(v string)`

SetBasketType sets BasketType field to given value.


### GetStartDate

`func (o *Coupon) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *Coupon) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *Coupon) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.


### GetUserLimit

`func (o *Coupon) GetUserLimit() int32`

GetUserLimit returns the UserLimit field if non-nil, zero value otherwise.

### GetUserLimitOk

`func (o *Coupon) GetUserLimitOk() (*int32, bool)`

GetUserLimitOk returns a tuple with the UserLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserLimit

`func (o *Coupon) SetUserLimit(v int32)`

SetUserLimit sets UserLimit field to given value.


### GetMinimum

`func (o *Coupon) GetMinimum() float32`

GetMinimum returns the Minimum field if non-nil, zero value otherwise.

### GetMinimumOk

`func (o *Coupon) GetMinimumOk() (*float32, bool)`

GetMinimumOk returns a tuple with the Minimum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimum

`func (o *Coupon) SetMinimum(v float32)`

SetMinimum sets Minimum field to given value.


### GetUsername

`func (o *Coupon) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *Coupon) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *Coupon) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetNote

`func (o *Coupon) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *Coupon) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *Coupon) SetNote(v string)`

SetNote sets Note field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


