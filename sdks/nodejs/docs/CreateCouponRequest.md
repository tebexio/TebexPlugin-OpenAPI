# TebexPluginApi.CreateCouponRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **String** |  | 
**effectiveOn** | **String** | What the coupon applies to. &#x60;cart&#x60;, &#x60;package&#x60; and &#x60;category&#x60; are also accepted. | 
**packages** | **[Number]** | The package IDs, when &#x60;effective_on&#x60; is &#x60;packages&#x60;. | [optional] 
**categories** | **[Number]** | The category IDs, when &#x60;effective_on&#x60; is &#x60;categories&#x60;. | [optional] 
**discountType** | **String** | &#x60;value&#x60; is also accepted for &#x60;amount&#x60;. | 
**discountPercentage** | **Number** |  | [optional] 
**discountAmount** | **Number** |  | [optional] 
**redeemUnlimited** | **String** | &#x60;\&quot;true\&quot;&#x60; for no usage limit; then &#x60;expire_limit&#x60; is ignored. | [optional] 
**expireLimit** | **Number** | How many times the coupon can be used. Defaults to 1. | [optional] 
**expireNever** | **String** | &#x60;\&quot;true\&quot;&#x60; for a coupon that never expires; then &#x60;expire_date&#x60; is ignored. | [optional] 
**expireDate** | **String** | When the coupon expires, in UTC. Any date PHP can parse. | [optional] 
**startDate** | **String** | When the coupon starts, in UTC. Any date PHP can parse. | [optional] 
**basketType** | **String** |  | [optional] [default to &#39;single&#39;]
**minimum** | **Number** | The minimum basket value. Defaults to 1. | [optional] 
**redeemLimit** | **Number** | How many times one player can use the coupon. 0 for no limit. | [optional] 
**discountApplicationMethod** | **Number** | How the discount is applied. Defaults to 0. | [optional] 
**note** | **String** |  | [optional] 
**username** | **String** | Restrict the coupon to one player (username or platform ID). | [optional] 



## Enum: EffectiveOnEnum


* `basket` (value: `"basket"`)

* `packages` (value: `"packages"`)

* `categories` (value: `"categories"`)





## Enum: DiscountTypeEnum


* `percentage` (value: `"percentage"`)

* `amount` (value: `"amount"`)





## Enum: RedeemUnlimitedEnum


* `true` (value: `"true"`)

* `false` (value: `"false"`)





## Enum: ExpireNeverEnum


* `true` (value: `"true"`)

* `false` (value: `"false"`)





## Enum: BasketTypeEnum


* `single` (value: `"single"`)

* `subscription` (value: `"subscription"`)

* `both` (value: `"both"`)




