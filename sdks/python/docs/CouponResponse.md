# CouponResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**data** | [**Coupon**](Coupon.md) |  | 

## Example

```python
from TebexPlugin.models.coupon_response import CouponResponse

# TODO update the JSON string below
json = "{}"
# create an instance of CouponResponse from a JSON string
coupon_response_instance = CouponResponse.from_json(json)
# print the JSON string representation of the object
print(CouponResponse.to_json())

# convert the object into a dict
coupon_response_dict = coupon_response_instance.to_dict()
# create an instance of CouponResponse from a dict
coupon_response_from_dict = CouponResponse.from_dict(coupon_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


