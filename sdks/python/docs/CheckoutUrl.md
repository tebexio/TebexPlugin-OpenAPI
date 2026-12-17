# CheckoutUrl


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**url** | **str** |  | 
**expires** | **str** | When the link expires (ISO 8601). | 
**ident** | **str** | The basket identifier, when a basket was created. | 

## Example

```python
from TebexPlugin.models.checkout_url import CheckoutUrl

# TODO update the JSON string below
json = "{}"
# create an instance of CheckoutUrl from a JSON string
checkout_url_instance = CheckoutUrl.from_json(json)
# print the JSON string representation of the object
print(CheckoutUrl.to_json())

# convert the object into a dict
checkout_url_dict = checkout_url_instance.to_dict()
# create an instance of CheckoutUrl from a dict
checkout_url_from_dict = CheckoutUrl.from_dict(checkout_url_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


