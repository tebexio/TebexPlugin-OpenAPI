

# CreateCouponRequest


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**code** | **String** |  |  |
|**effectiveOn** | [**EffectiveOnEnum**](#EffectiveOnEnum) | What the coupon applies to. &#x60;cart&#x60;, &#x60;package&#x60; and &#x60;category&#x60; are also accepted. |  |
|**packages** | **List&lt;Long&gt;** | The package IDs, when &#x60;effective_on&#x60; is &#x60;packages&#x60;. |  [optional] |
|**categories** | **List&lt;Long&gt;** | The category IDs, when &#x60;effective_on&#x60; is &#x60;categories&#x60;. |  [optional] |
|**discountType** | [**DiscountTypeEnum**](#DiscountTypeEnum) | &#x60;value&#x60; is also accepted for &#x60;amount&#x60;. |  |
|**discountPercentage** | **BigDecimal** |  |  [optional] |
|**discountAmount** | **BigDecimal** |  |  [optional] |
|**redeemUnlimited** | [**RedeemUnlimitedEnum**](#RedeemUnlimitedEnum) | &#x60;\&quot;true\&quot;&#x60; for no usage limit; then &#x60;expire_limit&#x60; is ignored. |  [optional] |
|**expireLimit** | **Integer** | How many times the coupon can be used. Defaults to 1. |  [optional] |
|**expireNever** | [**ExpireNeverEnum**](#ExpireNeverEnum) | &#x60;\&quot;true\&quot;&#x60; for a coupon that never expires; then &#x60;expire_date&#x60; is ignored. |  [optional] |
|**expireDate** | **String** | When the coupon expires, in UTC. Any date PHP can parse. |  [optional] |
|**startDate** | **String** | When the coupon starts, in UTC. Any date PHP can parse. |  [optional] |
|**basketType** | [**BasketTypeEnum**](#BasketTypeEnum) |  |  [optional] |
|**minimum** | **BigDecimal** | The minimum basket value. Defaults to 1. |  [optional] |
|**redeemLimit** | **Integer** | How many times one player can use the coupon. 0 for no limit. |  [optional] |
|**discountApplicationMethod** | **Integer** | How the discount is applied. Defaults to 0. |  [optional] |
|**note** | **String** |  |  [optional] |
|**username** | **String** | Restrict the coupon to one player (username or platform ID). |  [optional] |



## Enum: EffectiveOnEnum

| Name | Value |
|---- | -----|
| BASKET | &quot;basket&quot; |
| PACKAGES | &quot;packages&quot; |
| CATEGORIES | &quot;categories&quot; |



## Enum: DiscountTypeEnum

| Name | Value |
|---- | -----|
| PERCENTAGE | &quot;percentage&quot; |
| AMOUNT | &quot;amount&quot; |



## Enum: RedeemUnlimitedEnum

| Name | Value |
|---- | -----|
| TRUE | &quot;true&quot; |
| FALSE | &quot;false&quot; |



## Enum: ExpireNeverEnum

| Name | Value |
|---- | -----|
| TRUE | &quot;true&quot; |
| FALSE | &quot;false&quot; |



## Enum: BasketTypeEnum

| Name | Value |
|---- | -----|
| SINGLE | &quot;single&quot; |
| SUBSCRIPTION | &quot;subscription&quot; |
| BOTH | &quot;both&quot; |



