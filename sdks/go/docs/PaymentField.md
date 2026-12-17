# PaymentField

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **interface{}** | The field ID (a string for built-in fields, an integer for variables). | 
**Name** | **string** |  | 
**Value** | Pointer to **string** | Only on the custom price field. | [optional] 
**Description** | **string** |  | 
**Type** | **string** | &#x60;numeric&#x60;, &#x60;dropdown&#x60;, &#x60;discord_id&#x60;, &#x60;epic_id&#x60;, or a variable type such as &#x60;text&#x60;, &#x60;alpha&#x60;, &#x60;username&#x60;. | 
**Options** | Pointer to **interface{}** | The choices for a dropdown (an array), or &#x60;false&#x60; for other variable types. | [optional] 
**TextValidation** | Pointer to **interface{}** | The validation rules for a &#x60;text&#x60; variable (an object), or &#x60;false&#x60; for other types. | [optional] 
**Rules** | Pointer to **interface{}** | Length rules for the field (an object such as &#x60;{\&quot;min_length\&quot;: 1, \&quot;max_length\&quot;: 100}&#x60;). An empty array &#x60;[]&#x60; on the &#x60;discord_id&#x60; and &#x60;epic_id&#x60; fields. Not sent on the &#x60;server&#x60; field. | [optional] 
**UsernameValidation** | Pointer to [**PaymentFieldUsernameValidation**](PaymentFieldUsernameValidation.md) |  | [optional] 

## Methods

### NewPaymentField

`func NewPaymentField(id interface{}, name string, description string, type_ string, ) *PaymentField`

NewPaymentField instantiates a new PaymentField object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentFieldWithDefaults

`func NewPaymentFieldWithDefaults() *PaymentField`

NewPaymentFieldWithDefaults instantiates a new PaymentField object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PaymentField) GetId() interface{}`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PaymentField) GetIdOk() (*interface{}, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PaymentField) SetId(v interface{})`

SetId sets Id field to given value.


### SetIdNil

`func (o *PaymentField) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *PaymentField) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetName

`func (o *PaymentField) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PaymentField) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PaymentField) SetName(v string)`

SetName sets Name field to given value.


### GetValue

`func (o *PaymentField) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *PaymentField) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *PaymentField) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *PaymentField) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetDescription

`func (o *PaymentField) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *PaymentField) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *PaymentField) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetType

`func (o *PaymentField) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PaymentField) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PaymentField) SetType(v string)`

SetType sets Type field to given value.


### GetOptions

`func (o *PaymentField) GetOptions() interface{}`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *PaymentField) GetOptionsOk() (*interface{}, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *PaymentField) SetOptions(v interface{})`

SetOptions sets Options field to given value.

### HasOptions

`func (o *PaymentField) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### SetOptionsNil

`func (o *PaymentField) SetOptionsNil(b bool)`

 SetOptionsNil sets the value for Options to be an explicit nil

### UnsetOptions
`func (o *PaymentField) UnsetOptions()`

UnsetOptions ensures that no value is present for Options, not even an explicit nil
### GetTextValidation

`func (o *PaymentField) GetTextValidation() interface{}`

GetTextValidation returns the TextValidation field if non-nil, zero value otherwise.

### GetTextValidationOk

`func (o *PaymentField) GetTextValidationOk() (*interface{}, bool)`

GetTextValidationOk returns a tuple with the TextValidation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextValidation

`func (o *PaymentField) SetTextValidation(v interface{})`

SetTextValidation sets TextValidation field to given value.

### HasTextValidation

`func (o *PaymentField) HasTextValidation() bool`

HasTextValidation returns a boolean if a field has been set.

### SetTextValidationNil

`func (o *PaymentField) SetTextValidationNil(b bool)`

 SetTextValidationNil sets the value for TextValidation to be an explicit nil

### UnsetTextValidation
`func (o *PaymentField) UnsetTextValidation()`

UnsetTextValidation ensures that no value is present for TextValidation, not even an explicit nil
### GetRules

`func (o *PaymentField) GetRules() interface{}`

GetRules returns the Rules field if non-nil, zero value otherwise.

### GetRulesOk

`func (o *PaymentField) GetRulesOk() (*interface{}, bool)`

GetRulesOk returns a tuple with the Rules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRules

`func (o *PaymentField) SetRules(v interface{})`

SetRules sets Rules field to given value.

### HasRules

`func (o *PaymentField) HasRules() bool`

HasRules returns a boolean if a field has been set.

### SetRulesNil

`func (o *PaymentField) SetRulesNil(b bool)`

 SetRulesNil sets the value for Rules to be an explicit nil

### UnsetRules
`func (o *PaymentField) UnsetRules()`

UnsetRules ensures that no value is present for Rules, not even an explicit nil
### GetUsernameValidation

`func (o *PaymentField) GetUsernameValidation() PaymentFieldUsernameValidation`

GetUsernameValidation returns the UsernameValidation field if non-nil, zero value otherwise.

### GetUsernameValidationOk

`func (o *PaymentField) GetUsernameValidationOk() (*PaymentFieldUsernameValidation, bool)`

GetUsernameValidationOk returns a tuple with the UsernameValidation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsernameValidation

`func (o *PaymentField) SetUsernameValidation(v PaymentFieldUsernameValidation)`

SetUsernameValidation sets UsernameValidation field to given value.

### HasUsernameValidation

`func (o *PaymentField) HasUsernameValidation() bool`

HasUsernameValidation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


