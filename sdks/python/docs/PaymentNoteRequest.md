# PaymentNoteRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**note** | **str** |  | 

## Example

```python
from TebexPlugin.models.payment_note_request import PaymentNoteRequest

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentNoteRequest from a JSON string
payment_note_request_instance = PaymentNoteRequest.from_json(json)
# print the JSON string representation of the object
print(PaymentNoteRequest.to_json())

# convert the object into a dict
payment_note_request_dict = payment_note_request_instance.to_dict()
# create an instance of PaymentNoteRequest from a dict
payment_note_request_from_dict = PaymentNoteRequest.from_dict(payment_note_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


