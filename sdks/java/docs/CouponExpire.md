

# CouponExpire


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**redeemUnlimited** | [**RedeemUnlimitedEnum**](#RedeemUnlimitedEnum) | &#x60;\&quot;true\&quot;&#x60; or &#x60;\&quot;false\&quot;&#x60; (a string). |  |
|**expireNever** | [**ExpireNeverEnum**](#ExpireNeverEnum) | &#x60;\&quot;true\&quot;&#x60; or &#x60;\&quot;false\&quot;&#x60; (a string). |  |
|**limit** | **Integer** | How many times the coupon can be used. |  |
|**date** | **String** | When the coupon expires (ISO 8601). Meaningless when &#x60;expire_never&#x60; is &#x60;\&quot;true\&quot;&#x60;. |  |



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



