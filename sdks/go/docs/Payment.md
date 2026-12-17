# Payment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Amount** | **string** | The amount paid, with two decimal places. | 
**Date** | **string** | When the payment was made (ISO 8601). | 
**Gateway** | [**PaymentGateway**](PaymentGateway.md) |  | 
**Status** | [**PaymentStatus**](PaymentStatus.md) |  | 
**Currency** | [**Currency**](Currency.md) |  | 
**Email** | **string** |  | 
**Player** | [**PaymentPlayer**](PaymentPlayer.md) |  | 
**Packages** | [**[]PaymentPackagesInner**](PaymentPackagesInner.md) |  | 
**Notes** | [**[]PaymentNotesInner**](PaymentNotesInner.md) |  | 
**CreatorCode** | **NullableString** |  | 

## Methods

### NewPayment

`func NewPayment(id int64, amount string, date string, gateway PaymentGateway, status PaymentStatus, currency Currency, email string, player PaymentPlayer, packages []PaymentPackagesInner, notes []PaymentNotesInner, creatorCode NullableString, ) *Payment`

NewPayment instantiates a new Payment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentWithDefaults

`func NewPaymentWithDefaults() *Payment`

NewPaymentWithDefaults instantiates a new Payment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Payment) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Payment) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Payment) SetId(v int64)`

SetId sets Id field to given value.


### GetAmount

`func (o *Payment) GetAmount() string`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *Payment) GetAmountOk() (*string, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *Payment) SetAmount(v string)`

SetAmount sets Amount field to given value.


### GetDate

`func (o *Payment) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *Payment) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *Payment) SetDate(v string)`

SetDate sets Date field to given value.


### GetGateway

`func (o *Payment) GetGateway() PaymentGateway`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *Payment) GetGatewayOk() (*PaymentGateway, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *Payment) SetGateway(v PaymentGateway)`

SetGateway sets Gateway field to given value.


### GetStatus

`func (o *Payment) GetStatus() PaymentStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Payment) GetStatusOk() (*PaymentStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Payment) SetStatus(v PaymentStatus)`

SetStatus sets Status field to given value.


### GetCurrency

`func (o *Payment) GetCurrency() Currency`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *Payment) GetCurrencyOk() (*Currency, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *Payment) SetCurrency(v Currency)`

SetCurrency sets Currency field to given value.


### GetEmail

`func (o *Payment) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *Payment) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *Payment) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetPlayer

`func (o *Payment) GetPlayer() PaymentPlayer`

GetPlayer returns the Player field if non-nil, zero value otherwise.

### GetPlayerOk

`func (o *Payment) GetPlayerOk() (*PaymentPlayer, bool)`

GetPlayerOk returns a tuple with the Player field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayer

`func (o *Payment) SetPlayer(v PaymentPlayer)`

SetPlayer sets Player field to given value.


### GetPackages

`func (o *Payment) GetPackages() []PaymentPackagesInner`

GetPackages returns the Packages field if non-nil, zero value otherwise.

### GetPackagesOk

`func (o *Payment) GetPackagesOk() (*[]PaymentPackagesInner, bool)`

GetPackagesOk returns a tuple with the Packages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackages

`func (o *Payment) SetPackages(v []PaymentPackagesInner)`

SetPackages sets Packages field to given value.


### GetNotes

`func (o *Payment) GetNotes() []PaymentNotesInner`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *Payment) GetNotesOk() (*[]PaymentNotesInner, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *Payment) SetNotes(v []PaymentNotesInner)`

SetNotes sets Notes field to given value.


### GetCreatorCode

`func (o *Payment) GetCreatorCode() string`

GetCreatorCode returns the CreatorCode field if non-nil, zero value otherwise.

### GetCreatorCodeOk

`func (o *Payment) GetCreatorCodeOk() (*string, bool)`

GetCreatorCodeOk returns a tuple with the CreatorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatorCode

`func (o *Payment) SetCreatorCode(v string)`

SetCreatorCode sets CreatorCode field to given value.


### SetCreatorCodeNil

`func (o *Payment) SetCreatorCodeNil(b bool)`

 SetCreatorCodeNil sets the value for CreatorCode to be an explicit nil

### UnsetCreatorCode
`func (o *Payment) UnsetCreatorCode()`

UnsetCreatorCode ensures that no value is present for CreatorCode, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


