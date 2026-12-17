# OnlineCommand

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Command** | **string** |  | 
**Payment** | **NullableInt64** |  | 
**Package** | **NullableInt64** |  | 
**Conditions** | [**OnlineCommandConditions**](OnlineCommandConditions.md) |  | 

## Methods

### NewOnlineCommand

`func NewOnlineCommand(id int64, command string, payment NullableInt64, package_ NullableInt64, conditions OnlineCommandConditions, ) *OnlineCommand`

NewOnlineCommand instantiates a new OnlineCommand object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnlineCommandWithDefaults

`func NewOnlineCommandWithDefaults() *OnlineCommand`

NewOnlineCommandWithDefaults instantiates a new OnlineCommand object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OnlineCommand) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OnlineCommand) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OnlineCommand) SetId(v int64)`

SetId sets Id field to given value.


### GetCommand

`func (o *OnlineCommand) GetCommand() string`

GetCommand returns the Command field if non-nil, zero value otherwise.

### GetCommandOk

`func (o *OnlineCommand) GetCommandOk() (*string, bool)`

GetCommandOk returns a tuple with the Command field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommand

`func (o *OnlineCommand) SetCommand(v string)`

SetCommand sets Command field to given value.


### GetPayment

`func (o *OnlineCommand) GetPayment() int64`

GetPayment returns the Payment field if non-nil, zero value otherwise.

### GetPaymentOk

`func (o *OnlineCommand) GetPaymentOk() (*int64, bool)`

GetPaymentOk returns a tuple with the Payment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayment

`func (o *OnlineCommand) SetPayment(v int64)`

SetPayment sets Payment field to given value.


### SetPaymentNil

`func (o *OnlineCommand) SetPaymentNil(b bool)`

 SetPaymentNil sets the value for Payment to be an explicit nil

### UnsetPayment
`func (o *OnlineCommand) UnsetPayment()`

UnsetPayment ensures that no value is present for Payment, not even an explicit nil
### GetPackage

`func (o *OnlineCommand) GetPackage() int64`

GetPackage returns the Package field if non-nil, zero value otherwise.

### GetPackageOk

`func (o *OnlineCommand) GetPackageOk() (*int64, bool)`

GetPackageOk returns a tuple with the Package field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackage

`func (o *OnlineCommand) SetPackage(v int64)`

SetPackage sets Package field to given value.


### SetPackageNil

`func (o *OnlineCommand) SetPackageNil(b bool)`

 SetPackageNil sets the value for Package to be an explicit nil

### UnsetPackage
`func (o *OnlineCommand) UnsetPackage()`

UnsetPackage ensures that no value is present for Package, not even an explicit nil
### GetConditions

`func (o *OnlineCommand) GetConditions() OnlineCommandConditions`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *OnlineCommand) GetConditionsOk() (*OnlineCommandConditions, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *OnlineCommand) SetConditions(v OnlineCommandConditions)`

SetConditions sets Conditions field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


