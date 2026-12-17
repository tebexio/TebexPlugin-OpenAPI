# TebexPlugin.Model.Coupon

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **long** |  | 
**Code** | **string** |  | 
**Effective** | [**CouponEffective**](CouponEffective.md) |  | 
**Discount** | [**CouponDiscount**](CouponDiscount.md) |  | 
**Expire** | [**CouponExpire**](CouponExpire.md) |  | 
**BasketType** | **string** |  | 
**StartDate** | **string** | When the coupon starts (ISO 8601). | 
**UserLimit** | **int** | How many times one player can use the coupon. 0 for no limit. | 
**Minimum** | **decimal** | The minimum basket value. | 
**Username** | **string** | The only player who can use the coupon, or an empty string. | 
**Note** | **string** |  | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

