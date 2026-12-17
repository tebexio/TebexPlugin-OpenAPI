# CreatePaymentRequestPackagesInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**options** | **Dict[str, object]** | The package&#39;s options: &#x60;server&#x60;, &#x60;price&#x60;, &#x60;discord_id&#x60;, &#x60;quantity&#x60;, and any package variable by its identifier. Unknown keys are ignored. | [optional] 

## Example

```python
from TebexPlugin.models.create_payment_request_packages_inner import CreatePaymentRequestPackagesInner

# TODO update the JSON string below
json = "{}"
# create an instance of CreatePaymentRequestPackagesInner from a JSON string
create_payment_request_packages_inner_instance = CreatePaymentRequestPackagesInner.from_json(json)
# print the JSON string representation of the object
print(CreatePaymentRequestPackagesInner.to_json())

# convert the object into a dict
create_payment_request_packages_inner_dict = create_payment_request_packages_inner_instance.to_dict()
# create an instance of CreatePaymentRequestPackagesInner from a dict
create_payment_request_packages_inner_from_dict = CreatePaymentRequestPackagesInner.from_dict(create_payment_request_packages_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


