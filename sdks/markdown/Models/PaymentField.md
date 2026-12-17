# PaymentField
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | [**oas_any_type_not_mapped**](.md) | The field ID (a string for built-in fields, an integer for variables). | [default to null] |
| **name** | **String** |  | [default to null] |
| **value** | **String** | Only on the custom price field. | [optional] [default to null] |
| **description** | **String** |  | [default to null] |
| **type** | **String** | &#x60;numeric&#x60;, &#x60;dropdown&#x60;, &#x60;discord_id&#x60;, &#x60;epic_id&#x60;, or a variable type such as &#x60;text&#x60;, &#x60;alpha&#x60;, &#x60;username&#x60;. | [default to null] |
| **options** | [**oas_any_type_not_mapped**](.md) | The choices for a dropdown (an array), or &#x60;false&#x60; for other variable types. | [optional] [default to null] |
| **textValidation** | [**oas_any_type_not_mapped**](.md) | The validation rules for a &#x60;text&#x60; variable (an object), or &#x60;false&#x60; for other types. | [optional] [default to null] |
| **rules** | [**oas_any_type_not_mapped**](.md) | Length rules for the field (an object such as &#x60;{\&quot;min_length\&quot;: 1, \&quot;max_length\&quot;: 100}&#x60;). An empty array &#x60;[]&#x60; on the &#x60;discord_id&#x60; and &#x60;epic_id&#x60; fields. Not sent on the &#x60;server&#x60; field. | [optional] [default to null] |
| **usernameValidation** | [**PaymentField_usernameValidation**](PaymentField_usernameValidation.md) |  | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

