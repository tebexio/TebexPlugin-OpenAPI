# TebexPlugin.Model.PaymentField
A field the player fills in when buying a package. `id` and `name` are `price`, `server`, `discord_id` or `epic_id` for the built-in fields; for package variables `id` is the variable's numeric ID and `name` its identifier.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **Object** | The field ID (a string for built-in fields, an integer for variables). | 
**Name** | **string** |  | 
**Value** | **string** | Only on the custom price field. | [optional] 
**Description** | **string** |  | 
**Type** | **string** | &#x60;numeric&#x60;, &#x60;dropdown&#x60;, &#x60;discord_id&#x60;, &#x60;epic_id&#x60;, or a variable type such as &#x60;text&#x60;, &#x60;alpha&#x60;, &#x60;username&#x60;. | 
**Options** | **Object** | The choices for a dropdown (an array), or &#x60;false&#x60; for other variable types. | [optional] 
**TextValidation** | **Object** | The validation rules for a &#x60;text&#x60; variable (an object), or &#x60;false&#x60; for other types. | [optional] 
**Rules** | **Object** | Length rules for the field (an object such as &#x60;{\&quot;min_length\&quot;: 1, \&quot;max_length\&quot;: 100}&#x60;). An empty array &#x60;[]&#x60; on the &#x60;discord_id&#x60; and &#x60;epic_id&#x60; fields. Not sent on the &#x60;server&#x60; field. | [optional] 
**UsernameValidation** | [**PaymentFieldUsernameValidation**](PaymentFieldUsernameValidation.md) |  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

