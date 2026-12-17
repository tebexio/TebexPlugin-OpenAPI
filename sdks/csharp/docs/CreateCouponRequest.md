# TebexPlugin.Model.CreateCouponRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** |  | 
**EffectiveOn** | **string** | What the coupon applies to. &#x60;cart&#x60;, &#x60;package&#x60; and &#x60;category&#x60; are also accepted. | 
**Packages** | **List&lt;long&gt;** | The package IDs, when &#x60;effective_on&#x60; is &#x60;packages&#x60;. | [optional] 
**Categories** | **List&lt;long&gt;** | The category IDs, when &#x60;effective_on&#x60; is &#x60;categories&#x60;. | [optional] 
**DiscountType** | **string** | &#x60;value&#x60; is also accepted for &#x60;amount&#x60;. | 
**DiscountPercentage** | **decimal** |  | [optional] 
**DiscountAmount** | **decimal** |  | [optional] 
**RedeemUnlimited** | **string** | &#x60;\&quot;true\&quot;&#x60; for no usage limit; then &#x60;expire_limit&#x60; is ignored. | [optional] 
**ExpireLimit** | **int** | How many times the coupon can be used. Defaults to 1. | [optional] 
**ExpireNever** | **string** | &#x60;\&quot;true\&quot;&#x60; for a coupon that never expires; then &#x60;expire_date&#x60; is ignored. | [optional] 
**ExpireDate** | **string** | When the coupon expires, in UTC. Any date PHP can parse. | [optional] 
**StartDate** | **string** | When the coupon starts, in UTC. Any date PHP can parse. | [optional] 
**BasketType** | **string** |  | [optional] [default to BasketTypeEnum.Single]
**Minimum** | **decimal** | The minimum basket value. Defaults to 1. | [optional] 
**RedeemLimit** | **int** | How many times one player can use the coupon. 0 for no limit. | [optional] 
**DiscountApplicationMethod** | **int** | How the discount is applied. Defaults to 0. | [optional] 
**Note** | **string** |  | [optional] 
**Username** | **string** | Restrict the coupon to one player (username or platform ID). | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

