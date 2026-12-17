# # Coupon

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  |
**code** | **string** |  |
**effective** | [**\TebexPlugin\Model\CouponEffective**](CouponEffective.md) |  |
**discount** | [**\TebexPlugin\Model\CouponDiscount**](CouponDiscount.md) |  |
**expire** | [**\TebexPlugin\Model\CouponExpire**](CouponExpire.md) |  |
**basket_type** | **string** |  |
**start_date** | **string** | When the coupon starts (ISO 8601). |
**user_limit** | **int** | How many times one player can use the coupon. 0 for no limit. |
**minimum** | **float** | The minimum basket value. |
**username** | **string** | The only player who can use the coupon, or an empty string. |
**note** | **string** |  |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
