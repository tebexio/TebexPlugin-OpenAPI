

# Coupon


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **Long** |  |  |
|**code** | **String** |  |  |
|**effective** | [**CouponEffective**](CouponEffective.md) |  |  |
|**discount** | [**CouponDiscount**](CouponDiscount.md) |  |  |
|**expire** | [**CouponExpire**](CouponExpire.md) |  |  |
|**basketType** | [**BasketTypeEnum**](#BasketTypeEnum) |  |  |
|**startDate** | **String** | When the coupon starts (ISO 8601). |  |
|**userLimit** | **Integer** | How many times one player can use the coupon. 0 for no limit. |  |
|**minimum** | **BigDecimal** | The minimum basket value. |  |
|**username** | **String** | The only player who can use the coupon, or an empty string. |  |
|**note** | **String** |  |  |



## Enum: BasketTypeEnum

| Name | Value |
|---- | -----|
| BOTH | &quot;both&quot; |
| SINGLE | &quot;single&quot; |
| SUBSCRIPTION | &quot;subscription&quot; |



