# PaymentFieldUsernameValidation

Only on `username` variables.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**game_type_id** | **int** |  | [optional] 

## Example

```python
from TebexPlugin.models.payment_field_username_validation import PaymentFieldUsernameValidation

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentFieldUsernameValidation from a JSON string
payment_field_username_validation_instance = PaymentFieldUsernameValidation.from_json(json)
# print the JSON string representation of the object
print(PaymentFieldUsernameValidation.to_json())

# convert the object into a dict
payment_field_username_validation_dict = payment_field_username_validation_instance.to_dict()
# create an instance of PaymentFieldUsernameValidation from a dict
payment_field_username_validation_from_dict = PaymentFieldUsernameValidation.from_dict(payment_field_username_validation_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


