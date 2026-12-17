# CreatePaymentRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**username_id** | **str** | The player&#39;s platform ID. Takes priority over &#x60;ign&#x60;. | [optional] 
**ign** | **str** | The player&#39;s username. | [optional] 
**price** | **float** | The amount the player paid. | 
**packages** | [**List[CreatePaymentRequestPackagesInner]**](CreatePaymentRequestPackagesInner.md) |  | 
**note** | **str** | A note to add to the payment. | [optional] 

## Example

```python
from TebexPlugin.models.create_payment_request import CreatePaymentRequest

# TODO update the JSON string below
json = "{}"
# create an instance of CreatePaymentRequest from a JSON string
create_payment_request_instance = CreatePaymentRequest.from_json(json)
# print the JSON string representation of the object
print(CreatePaymentRequest.to_json())

# convert the object into a dict
create_payment_request_dict = create_payment_request_instance.to_dict()
# create an instance of CreatePaymentRequest from a dict
create_payment_request_from_dict = CreatePaymentRequest.from_dict(create_payment_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


