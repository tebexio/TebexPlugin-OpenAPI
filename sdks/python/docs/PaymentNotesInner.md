# PaymentNotesInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**created_at** | **str** | &#x60;Y-m-d H:i:s&#x60; in UTC. | 
**note** | **str** |  | 

## Example

```python
from TebexPlugin.models.payment_notes_inner import PaymentNotesInner

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentNotesInner from a JSON string
payment_notes_inner_instance = PaymentNotesInner.from_json(json)
# print the JSON string representation of the object
print(PaymentNotesInner.to_json())

# convert the object into a dict
payment_notes_inner_dict = payment_notes_inner_instance.to_dict()
# create an instance of PaymentNotesInner from a dict
payment_notes_inner_from_dict = PaymentNotesInner.from_dict(payment_notes_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


