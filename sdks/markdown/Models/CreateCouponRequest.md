# CreateCouponRequest
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **code** | **String** |  | [default to null] |
| **effective\_on** | **String** | What the coupon applies to. &#x60;cart&#x60;, &#x60;package&#x60; and &#x60;category&#x60; are also accepted. | [default to null] |
| **packages** | **List** | The package IDs, when &#x60;effective_on&#x60; is &#x60;packages&#x60;. | [optional] [default to null] |
| **categories** | **List** | The category IDs, when &#x60;effective_on&#x60; is &#x60;categories&#x60;. | [optional] [default to null] |
| **discount\_type** | **String** | &#x60;value&#x60; is also accepted for &#x60;amount&#x60;. | [default to null] |
| **discount\_percentage** | **BigDecimal** |  | [optional] [default to null] |
| **discount\_amount** | **BigDecimal** |  | [optional] [default to null] |
| **redeem\_unlimited** | **String** | &#x60;\&quot;true\&quot;&#x60; for no usage limit; then &#x60;expire_limit&#x60; is ignored. | [optional] [default to null] |
| **expire\_limit** | **Integer** | How many times the coupon can be used. Defaults to 1. | [optional] [default to null] |
| **expire\_never** | **String** | &#x60;\&quot;true\&quot;&#x60; for a coupon that never expires; then &#x60;expire_date&#x60; is ignored. | [optional] [default to null] |
| **expire\_date** | **String** | When the coupon expires, in UTC. Any date PHP can parse. | [optional] [default to null] |
| **start\_date** | **String** | When the coupon starts, in UTC. Any date PHP can parse. | [optional] [default to null] |
| **basket\_type** | **String** |  | [optional] [default to single] |
| **minimum** | **BigDecimal** | The minimum basket value. Defaults to 1. | [optional] [default to null] |
| **redeem\_limit** | **Integer** | How many times one player can use the coupon. 0 for no limit. | [optional] [default to null] |
| **discount\_application\_method** | **Integer** | How the discount is applied. Defaults to 0. | [optional] [default to null] |
| **note** | **String** |  | [optional] [default to null] |
| **username** | **String** | Restrict the coupon to one player (username or platform ID). | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

