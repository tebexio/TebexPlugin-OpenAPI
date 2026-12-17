# CouponDiscount


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**type** | **str** |  | 
**percentage** | **float** |  | 
**value** | **float** |  | 

## Example

```python
from TebexPlugin.models.coupon_discount import CouponDiscount

# TODO update the JSON string below
json = "{}"
# create an instance of CouponDiscount from a JSON string
coupon_discount_instance = CouponDiscount.from_json(json)
# print the JSON string representation of the object
print(CouponDiscount.to_json())

# convert the object into a dict
coupon_discount_dict = coupon_discount_instance.to_dict()
# create an instance of CouponDiscount from a dict
coupon_discount_from_dict = CouponDiscount.from_dict(coupon_discount_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


