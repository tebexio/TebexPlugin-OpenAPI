# OfflineCommand

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Command** | **string** |  | 
**Payment** | **NullableInt64** | The payment ID, or null when the command was not created by a payment. | 
**Package** | **NullableInt64** | The package ID, or null when the command was not created by a package. | 
**Conditions** | [**OfflineCommandConditions**](OfflineCommandConditions.md) |  | 
**Player** | [**CommandPlayer**](CommandPlayer.md) |  | 

## Methods

### NewOfflineCommand

`func NewOfflineCommand(id int64, command string, payment NullableInt64, package_ NullableInt64, conditions OfflineCommandConditions, player CommandPlayer, ) *OfflineCommand`

NewOfflineCommand instantiates a new OfflineCommand object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfflineCommandWithDefaults

`func NewOfflineCommandWithDefaults() *OfflineCommand`

NewOfflineCommandWithDefaults instantiates a new OfflineCommand object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OfflineCommand) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OfflineCommand) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OfflineCommand) SetId(v int64)`

SetId sets Id field to given value.


### GetCommand

`func (o *OfflineCommand) GetCommand() string`

GetCommand returns the Command field if non-nil, zero value otherwise.

### GetCommandOk

`func (o *OfflineCommand) GetCommandOk() (*string, bool)`

GetCommandOk returns a tuple with the Command field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommand

`func (o *OfflineCommand) SetCommand(v string)`

SetCommand sets Command field to given value.


### GetPayment

`func (o *OfflineCommand) GetPayment() int64`

GetPayment returns the Payment field if non-nil, zero value otherwise.

### GetPaymentOk

`func (o *OfflineCommand) GetPaymentOk() (*int64, bool)`

GetPaymentOk returns a tuple with the Payment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayment

`func (o *OfflineCommand) SetPayment(v int64)`

SetPayment sets Payment field to given value.


### SetPaymentNil

`func (o *OfflineCommand) SetPaymentNil(b bool)`

 SetPaymentNil sets the value for Payment to be an explicit nil

### UnsetPayment
`func (o *OfflineCommand) UnsetPayment()`

UnsetPayment ensures that no value is present for Payment, not even an explicit nil
### GetPackage

`func (o *OfflineCommand) GetPackage() int64`

GetPackage returns the Package field if non-nil, zero value otherwise.

### GetPackageOk

`func (o *OfflineCommand) GetPackageOk() (*int64, bool)`

GetPackageOk returns a tuple with the Package field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackage

`func (o *OfflineCommand) SetPackage(v int64)`

SetPackage sets Package field to given value.


### SetPackageNil

`func (o *OfflineCommand) SetPackageNil(b bool)`

 SetPackageNil sets the value for Package to be an explicit nil

### UnsetPackage
`func (o *OfflineCommand) UnsetPackage()`

UnsetPackage ensures that no value is present for Package, not even an explicit nil
### GetConditions

`func (o *OfflineCommand) GetConditions() OfflineCommandConditions`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *OfflineCommand) GetConditionsOk() (*OfflineCommandConditions, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *OfflineCommand) SetConditions(v OfflineCommandConditions)`

SetConditions sets Conditions field to given value.


### GetPlayer

`func (o *OfflineCommand) GetPlayer() CommandPlayer`

GetPlayer returns the Player field if non-nil, zero value otherwise.

### GetPlayerOk

`func (o *OfflineCommand) GetPlayerOk() (*CommandPlayer, bool)`

GetPlayerOk returns a tuple with the Player field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayer

`func (o *OfflineCommand) SetPlayer(v CommandPlayer)`

SetPlayer sets Player field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


