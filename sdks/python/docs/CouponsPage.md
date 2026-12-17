# CouponsPage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**pagination** | [**Pagination**](Pagination.md) |  | 
**data** | [**List[Coupon]**](Coupon.md) |  | 

## Example

```python
from TebexPlugin.models.coupons_page import CouponsPage

# TODO update the JSON string below
json = "{}"
# create an instance of CouponsPage from a JSON string
coupons_page_instance = CouponsPage.from_json(json)
# print the JSON string representation of the object
print(CouponsPage.to_json())

# convert the object into a dict
coupons_page_dict = coupons_page_instance.to_dict()
# create an instance of CouponsPage from a dict
coupons_page_from_dict = CouponsPage.from_dict(coupons_page_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


