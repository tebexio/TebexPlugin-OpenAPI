# CouponEffective


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**type** | **str** |  | 
**packages** | **List[int]** |  | 
**categories** | **List[int]** |  | 

## Example

```python
from TebexPlugin.models.coupon_effective import CouponEffective

# TODO update the JSON string below
json = "{}"
# create an instance of CouponEffective from a JSON string
coupon_effective_instance = CouponEffective.from_json(json)
# print the JSON string representation of the object
print(CouponEffective.to_json())

# convert the object into a dict
coupon_effective_dict = coupon_effective_instance.to_dict()
# create an instance of CouponEffective from a dict
coupon_effective_from_dict = CouponEffective.from_dict(coupon_effective_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


