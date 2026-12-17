# CouponExpire

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RedeemUnlimited** | **string** | &#x60;\&quot;true\&quot;&#x60; or &#x60;\&quot;false\&quot;&#x60; (a string). | 
**ExpireNever** | **string** | &#x60;\&quot;true\&quot;&#x60; or &#x60;\&quot;false\&quot;&#x60; (a string). | 
**Limit** | **int32** | How many times the coupon can be used. | 
**Date** | **string** | When the coupon expires (ISO 8601). Meaningless when &#x60;expire_never&#x60; is &#x60;\&quot;true\&quot;&#x60;. | 

## Methods

### NewCouponExpire

`func NewCouponExpire(redeemUnlimited string, expireNever string, limit int32, date string, ) *CouponExpire`

NewCouponExpire instantiates a new CouponExpire object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCouponExpireWithDefaults

`func NewCouponExpireWithDefaults() *CouponExpire`

NewCouponExpireWithDefaults instantiates a new CouponExpire object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRedeemUnlimited

`func (o *CouponExpire) GetRedeemUnlimited() string`

GetRedeemUnlimited returns the RedeemUnlimited field if non-nil, zero value otherwise.

### GetRedeemUnlimitedOk

`func (o *CouponExpire) GetRedeemUnlimitedOk() (*string, bool)`

GetRedeemUnlimitedOk returns a tuple with the RedeemUnlimited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedeemUnlimited

`func (o *CouponExpire) SetRedeemUnlimited(v string)`

SetRedeemUnlimited sets RedeemUnlimited field to given value.


### GetExpireNever

`func (o *CouponExpire) GetExpireNever() string`

GetExpireNever returns the ExpireNever field if non-nil, zero value otherwise.

### GetExpireNeverOk

`func (o *CouponExpire) GetExpireNeverOk() (*string, bool)`

GetExpireNeverOk returns a tuple with the ExpireNever field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireNever

`func (o *CouponExpire) SetExpireNever(v string)`

SetExpireNever sets ExpireNever field to given value.


### GetLimit

`func (o *CouponExpire) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *CouponExpire) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *CouponExpire) SetLimit(v int32)`

SetLimit sets Limit field to given value.


### GetDate

`func (o *CouponExpire) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *CouponExpire) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *CouponExpire) SetDate(v string)`

SetDate sets Date field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


