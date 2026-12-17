# PaymentPackagesInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**quantity** | **int** |  | 
**id** | **int** |  | 
**name** | **str** |  | 

## Example

```python
from TebexPlugin.models.payment_packages_inner import PaymentPackagesInner

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentPackagesInner from a JSON string
payment_packages_inner_instance = PaymentPackagesInner.from_json(json)
# print the JSON string representation of the object
print(PaymentPackagesInner.to_json())

# convert the object into a dict
payment_packages_inner_dict = payment_packages_inner_instance.to_dict()
# create an instance of PaymentPackagesInner from a dict
payment_packages_inner_from_dict = PaymentPackagesInner.from_dict(payment_packages_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


