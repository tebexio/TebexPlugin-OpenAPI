# TebexPluginApi.Coupon

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **Number** |  | 
**code** | **String** |  | 
**effective** | [**CouponEffective**](CouponEffective.md) |  | 
**discount** | [**CouponDiscount**](CouponDiscount.md) |  | 
**expire** | [**CouponExpire**](CouponExpire.md) |  | 
**basketType** | **String** |  | 
**startDate** | **String** | When the coupon starts (ISO 8601). | 
**userLimit** | **Number** | How many times one player can use the coupon. 0 for no limit. | 
**minimum** | **Number** | The minimum basket value. | 
**username** | **String** | The only player who can use the coupon, or an empty string. | 
**note** | **String** |  | 



## Enum: BasketTypeEnum


* `both` (value: `"both"`)

* `single` (value: `"single"`)

* `subscription` (value: `"subscription"`)




