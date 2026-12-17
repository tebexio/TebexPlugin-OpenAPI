# # PaymentField

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **mixed** | The field ID (a string for built-in fields, an integer for variables). |
**name** | **string** |  |
**value** | **string** | Only on the custom price field. | [optional]
**description** | **string** |  |
**type** | **string** | &#x60;numeric&#x60;, &#x60;dropdown&#x60;, &#x60;discord_id&#x60;, &#x60;epic_id&#x60;, or a variable type such as &#x60;text&#x60;, &#x60;alpha&#x60;, &#x60;username&#x60;. |
**options** | **mixed** | The choices for a dropdown (an array), or &#x60;false&#x60; for other variable types. | [optional]
**text_validation** | **mixed** | The validation rules for a &#x60;text&#x60; variable (an object), or &#x60;false&#x60; for other types. | [optional]
**rules** | **mixed** | Length rules for the field (an object such as &#x60;{\&quot;min_length\&quot;: 1, \&quot;max_length\&quot;: 100}&#x60;). An empty array &#x60;[]&#x60; on the &#x60;discord_id&#x60; and &#x60;epic_id&#x60; fields. Not sent on the &#x60;server&#x60; field. | [optional]
**username_validation** | [**\TebexPlugin\Model\PaymentFieldUsernameValidation**](PaymentFieldUsernameValidation.md) |  | [optional]

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
