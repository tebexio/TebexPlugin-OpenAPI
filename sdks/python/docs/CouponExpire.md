# CouponExpire


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**redeem_unlimited** | **str** | &#x60;\&quot;true\&quot;&#x60; or &#x60;\&quot;false\&quot;&#x60; (a string). | 
**expire_never** | **str** | &#x60;\&quot;true\&quot;&#x60; or &#x60;\&quot;false\&quot;&#x60; (a string). | 
**limit** | **int** | How many times the coupon can be used. | 
**var_date** | **str** | When the coupon expires (ISO 8601). Meaningless when &#x60;expire_never&#x60; is &#x60;\&quot;true\&quot;&#x60;. | 

## Example

```python
from TebexPlugin.models.coupon_expire import CouponExpire

# TODO update the JSON string below
json = "{}"
# create an instance of CouponExpire from a JSON string
coupon_expire_instance = CouponExpire.from_json(json)
# print the JSON string representation of the object
print(CouponExpire.to_json())

# convert the object into a dict
coupon_expire_dict = coupon_expire_instance.to_dict()
# create an instance of CouponExpire from a dict
coupon_expire_from_dict = CouponExpire.from_dict(coupon_expire_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


