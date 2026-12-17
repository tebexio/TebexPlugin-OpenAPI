# CheckoutRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**package_id** | **int** | The package to put in the basket. Used when &#x60;category_id&#x60; is not given. | [optional] 
**category_id** | **int** | The category to open instead of a package. | [optional] 
**username** | **str** | The player&#39;s username. | [optional] 
**username_id** | **str** | The player&#39;s platform ID. Used when &#x60;username&#x60; is not given. | [optional] 

## Example

```python
from TebexPlugin.models.checkout_request import CheckoutRequest

# TODO update the JSON string below
json = "{}"
# create an instance of CheckoutRequest from a JSON string
checkout_request_instance = CheckoutRequest.from_json(json)
# print the JSON string representation of the object
print(CheckoutRequest.to_json())

# convert the object into a dict
checkout_request_dict = checkout_request_instance.to_dict()
# create an instance of CheckoutRequest from a dict
checkout_request_from_dict = CheckoutRequest.from_dict(checkout_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


