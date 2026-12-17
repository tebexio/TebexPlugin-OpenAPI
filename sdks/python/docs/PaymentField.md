# PaymentField

A field the player fills in when buying a package. `id` and `name` are `price`, `server`, `discord_id` or `epic_id` for the built-in fields; for package variables `id` is the variable's numeric ID and `name` its identifier.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **object** | The field ID (a string for built-in fields, an integer for variables). | 
**name** | **str** |  | 
**value** | **str** | Only on the custom price field. | [optional] 
**description** | **str** |  | 
**type** | **str** | &#x60;numeric&#x60;, &#x60;dropdown&#x60;, &#x60;discord_id&#x60;, &#x60;epic_id&#x60;, or a variable type such as &#x60;text&#x60;, &#x60;alpha&#x60;, &#x60;username&#x60;. | 
**options** | **object** | The choices for a dropdown (an array), or &#x60;false&#x60; for other variable types. | [optional] 
**text_validation** | **object** | The validation rules for a &#x60;text&#x60; variable (an object), or &#x60;false&#x60; for other types. | [optional] 
**rules** | **object** | Length rules for the field (an object such as &#x60;{\&quot;min_length\&quot;: 1, \&quot;max_length\&quot;: 100}&#x60;). An empty array &#x60;[]&#x60; on the &#x60;discord_id&#x60; and &#x60;epic_id&#x60; fields. Not sent on the &#x60;server&#x60; field. | [optional] 
**username_validation** | [**PaymentFieldUsernameValidation**](PaymentFieldUsernameValidation.md) |  | [optional] 

## Example

```python
from TebexPlugin.models.payment_field import PaymentField

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentField from a JSON string
payment_field_instance = PaymentField.from_json(json)
# print the JSON string representation of the object
print(PaymentField.to_json())

# convert the object into a dict
payment_field_dict = payment_field_instance.to_dict()
# create an instance of PaymentField from a dict
payment_field_from_dict = PaymentField.from_dict(payment_field_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


