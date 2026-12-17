# Coupon


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**code** | **str** |  | 
**effective** | [**CouponEffective**](CouponEffective.md) |  | 
**discount** | [**CouponDiscount**](CouponDiscount.md) |  | 
**expire** | [**CouponExpire**](CouponExpire.md) |  | 
**basket_type** | **str** |  | 
**start_date** | **str** | When the coupon starts (ISO 8601). | 
**user_limit** | **int** | How many times one player can use the coupon. 0 for no limit. | 
**minimum** | **float** | The minimum basket value. | 
**username** | **str** | The only player who can use the coupon, or an empty string. | 
**note** | **str** |  | 

## Example

```python
from TebexPlugin.models.coupon import Coupon

# TODO update the JSON string below
json = "{}"
# create an instance of Coupon from a JSON string
coupon_instance = Coupon.from_json(json)
# print the JSON string representation of the object
print(Coupon.to_json())

# convert the object into a dict
coupon_dict = coupon_instance.to_dict()
# create an instance of Coupon from a dict
coupon_from_dict = Coupon.from_dict(coupon_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


