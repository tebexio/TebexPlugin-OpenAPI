# Package

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Name** | **string** |  | 
**Image** | **interface{}** | The image URL (a string), or &#x60;false&#x60; when there is no image. | 
**Price** | **float32** |  | 
**ExpiryLength** | **int32** | How long the package lasts, in &#x60;expiry_period&#x60; units. 0 when it does not expire. | 
**ExpiryPeriod** | **string** |  | 
**Type** | **string** |  | 
**Category** | [**PackageCategory**](PackageCategory.md) |  | 
**GlobalLimit** | **int32** | How many times the package can be bought by anyone per &#x60;global_limit_period&#x60;. 0 for no limit. | 
**GlobalLimitPeriod** | [**LimitPeriod**](LimitPeriod.md) |  | 
**UserLimit** | **int32** | How many times one player can buy the package per &#x60;user_limit_period&#x60;. 0 for no limit. | 
**UserLimitPeriod** | [**LimitPeriod**](LimitPeriod.md) |  | 
**Servers** | [**[]ServerInfo**](ServerInfo.md) | The game servers the package&#39;s commands run on. | 
**RequiredPackages** | **[]int64** | Packages the player must own before buying this one. | 
**RequireAny** | **bool** | True when owning any one of &#x60;required_packages&#x60; is enough. | 
**CreateGiftcard** | **interface{}** | The value of the gift card the package creates (a number), or &#x60;false&#x60; when it creates none. | 
**ShowUntil** | **NullableString** | When the package is removed from the store, or null. | 
**GuiItem** | **string** |  | 
**Disabled** | **bool** |  | 
**DisableQuantity** | **bool** |  | 
**CustomPrice** | **bool** |  | 
**ChooseServer** | **bool** |  | 
**LimitExpires** | **bool** |  | 
**InheritCommands** | **bool** |  | 
**VariableGiftcard** | **bool** |  | 
**Description** | Pointer to **string** | The package description. Only present when &#x60;verbose&#x60; is set on &#x60;GET /packages&#x60;. | [optional] 

## Methods

### NewPackage

`func NewPackage(id int64, name string, image interface{}, price float32, expiryLength int32, expiryPeriod string, type_ string, category PackageCategory, globalLimit int32, globalLimitPeriod LimitPeriod, userLimit int32, userLimitPeriod LimitPeriod, servers []ServerInfo, requiredPackages []int64, requireAny bool, createGiftcard interface{}, showUntil NullableString, guiItem string, disabled bool, disableQuantity bool, customPrice bool, chooseServer bool, limitExpires bool, inheritCommands bool, variableGiftcard bool, ) *Package`

NewPackage instantiates a new Package object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPackageWithDefaults

`func NewPackageWithDefaults() *Package`

NewPackageWithDefaults instantiates a new Package object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Package) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Package) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Package) SetId(v int64)`

SetId sets Id field to given value.


### GetName

`func (o *Package) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Package) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Package) SetName(v string)`

SetName sets Name field to given value.


### GetImage

`func (o *Package) GetImage() interface{}`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *Package) GetImageOk() (*interface{}, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *Package) SetImage(v interface{})`

SetImage sets Image field to given value.


### SetImageNil

`func (o *Package) SetImageNil(b bool)`

 SetImageNil sets the value for Image to be an explicit nil

### UnsetImage
`func (o *Package) UnsetImage()`

UnsetImage ensures that no value is present for Image, not even an explicit nil
### GetPrice

`func (o *Package) GetPrice() float32`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *Package) GetPriceOk() (*float32, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *Package) SetPrice(v float32)`

SetPrice sets Price field to given value.


### GetExpiryLength

`func (o *Package) GetExpiryLength() int32`

GetExpiryLength returns the ExpiryLength field if non-nil, zero value otherwise.

### GetExpiryLengthOk

`func (o *Package) GetExpiryLengthOk() (*int32, bool)`

GetExpiryLengthOk returns a tuple with the ExpiryLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiryLength

`func (o *Package) SetExpiryLength(v int32)`

SetExpiryLength sets ExpiryLength field to given value.


### GetExpiryPeriod

`func (o *Package) GetExpiryPeriod() string`

GetExpiryPeriod returns the ExpiryPeriod field if non-nil, zero value otherwise.

### GetExpiryPeriodOk

`func (o *Package) GetExpiryPeriodOk() (*string, bool)`

GetExpiryPeriodOk returns a tuple with the ExpiryPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiryPeriod

`func (o *Package) SetExpiryPeriod(v string)`

SetExpiryPeriod sets ExpiryPeriod field to given value.


### GetType

`func (o *Package) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Package) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Package) SetType(v string)`

SetType sets Type field to given value.


### GetCategory

`func (o *Package) GetCategory() PackageCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *Package) GetCategoryOk() (*PackageCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *Package) SetCategory(v PackageCategory)`

SetCategory sets Category field to given value.


### GetGlobalLimit

`func (o *Package) GetGlobalLimit() int32`

GetGlobalLimit returns the GlobalLimit field if non-nil, zero value otherwise.

### GetGlobalLimitOk

`func (o *Package) GetGlobalLimitOk() (*int32, bool)`

GetGlobalLimitOk returns a tuple with the GlobalLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalLimit

`func (o *Package) SetGlobalLimit(v int32)`

SetGlobalLimit sets GlobalLimit field to given value.


### GetGlobalLimitPeriod

`func (o *Package) GetGlobalLimitPeriod() LimitPeriod`

GetGlobalLimitPeriod returns the GlobalLimitPeriod field if non-nil, zero value otherwise.

### GetGlobalLimitPeriodOk

`func (o *Package) GetGlobalLimitPeriodOk() (*LimitPeriod, bool)`

GetGlobalLimitPeriodOk returns a tuple with the GlobalLimitPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalLimitPeriod

`func (o *Package) SetGlobalLimitPeriod(v LimitPeriod)`

SetGlobalLimitPeriod sets GlobalLimitPeriod field to given value.


### GetUserLimit

`func (o *Package) GetUserLimit() int32`

GetUserLimit returns the UserLimit field if non-nil, zero value otherwise.

### GetUserLimitOk

`func (o *Package) GetUserLimitOk() (*int32, bool)`

GetUserLimitOk returns a tuple with the UserLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserLimit

`func (o *Package) SetUserLimit(v int32)`

SetUserLimit sets UserLimit field to given value.


### GetUserLimitPeriod

`func (o *Package) GetUserLimitPeriod() LimitPeriod`

GetUserLimitPeriod returns the UserLimitPeriod field if non-nil, zero value otherwise.

### GetUserLimitPeriodOk

`func (o *Package) GetUserLimitPeriodOk() (*LimitPeriod, bool)`

GetUserLimitPeriodOk returns a tuple with the UserLimitPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserLimitPeriod

`func (o *Package) SetUserLimitPeriod(v LimitPeriod)`

SetUserLimitPeriod sets UserLimitPeriod field to given value.


### GetServers

`func (o *Package) GetServers() []ServerInfo`

GetServers returns the Servers field if non-nil, zero value otherwise.

### GetServersOk

`func (o *Package) GetServersOk() (*[]ServerInfo, bool)`

GetServersOk returns a tuple with the Servers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServers

`func (o *Package) SetServers(v []ServerInfo)`

SetServers sets Servers field to given value.


### GetRequiredPackages

`func (o *Package) GetRequiredPackages() []int64`

GetRequiredPackages returns the RequiredPackages field if non-nil, zero value otherwise.

### GetRequiredPackagesOk

`func (o *Package) GetRequiredPackagesOk() (*[]int64, bool)`

GetRequiredPackagesOk returns a tuple with the RequiredPackages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiredPackages

`func (o *Package) SetRequiredPackages(v []int64)`

SetRequiredPackages sets RequiredPackages field to given value.


### GetRequireAny

`func (o *Package) GetRequireAny() bool`

GetRequireAny returns the RequireAny field if non-nil, zero value otherwise.

### GetRequireAnyOk

`func (o *Package) GetRequireAnyOk() (*bool, bool)`

GetRequireAnyOk returns a tuple with the RequireAny field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireAny

`func (o *Package) SetRequireAny(v bool)`

SetRequireAny sets RequireAny field to given value.


### GetCreateGiftcard

`func (o *Package) GetCreateGiftcard() interface{}`

GetCreateGiftcard returns the CreateGiftcard field if non-nil, zero value otherwise.

### GetCreateGiftcardOk

`func (o *Package) GetCreateGiftcardOk() (*interface{}, bool)`

GetCreateGiftcardOk returns a tuple with the CreateGiftcard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateGiftcard

`func (o *Package) SetCreateGiftcard(v interface{})`

SetCreateGiftcard sets CreateGiftcard field to given value.


### SetCreateGiftcardNil

`func (o *Package) SetCreateGiftcardNil(b bool)`

 SetCreateGiftcardNil sets the value for CreateGiftcard to be an explicit nil

### UnsetCreateGiftcard
`func (o *Package) UnsetCreateGiftcard()`

UnsetCreateGiftcard ensures that no value is present for CreateGiftcard, not even an explicit nil
### GetShowUntil

`func (o *Package) GetShowUntil() string`

GetShowUntil returns the ShowUntil field if non-nil, zero value otherwise.

### GetShowUntilOk

`func (o *Package) GetShowUntilOk() (*string, bool)`

GetShowUntilOk returns a tuple with the ShowUntil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowUntil

`func (o *Package) SetShowUntil(v string)`

SetShowUntil sets ShowUntil field to given value.


### SetShowUntilNil

`func (o *Package) SetShowUntilNil(b bool)`

 SetShowUntilNil sets the value for ShowUntil to be an explicit nil

### UnsetShowUntil
`func (o *Package) UnsetShowUntil()`

UnsetShowUntil ensures that no value is present for ShowUntil, not even an explicit nil
### GetGuiItem

`func (o *Package) GetGuiItem() string`

GetGuiItem returns the GuiItem field if non-nil, zero value otherwise.

### GetGuiItemOk

`func (o *Package) GetGuiItemOk() (*string, bool)`

GetGuiItemOk returns a tuple with the GuiItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuiItem

`func (o *Package) SetGuiItem(v string)`

SetGuiItem sets GuiItem field to given value.


### GetDisabled

`func (o *Package) GetDisabled() bool`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *Package) GetDisabledOk() (*bool, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *Package) SetDisabled(v bool)`

SetDisabled sets Disabled field to given value.


### GetDisableQuantity

`func (o *Package) GetDisableQuantity() bool`

GetDisableQuantity returns the DisableQuantity field if non-nil, zero value otherwise.

### GetDisableQuantityOk

`func (o *Package) GetDisableQuantityOk() (*bool, bool)`

GetDisableQuantityOk returns a tuple with the DisableQuantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableQuantity

`func (o *Package) SetDisableQuantity(v bool)`

SetDisableQuantity sets DisableQuantity field to given value.


### GetCustomPrice

`func (o *Package) GetCustomPrice() bool`

GetCustomPrice returns the CustomPrice field if non-nil, zero value otherwise.

### GetCustomPriceOk

`func (o *Package) GetCustomPriceOk() (*bool, bool)`

GetCustomPriceOk returns a tuple with the CustomPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomPrice

`func (o *Package) SetCustomPrice(v bool)`

SetCustomPrice sets CustomPrice field to given value.


### GetChooseServer

`func (o *Package) GetChooseServer() bool`

GetChooseServer returns the ChooseServer field if non-nil, zero value otherwise.

### GetChooseServerOk

`func (o *Package) GetChooseServerOk() (*bool, bool)`

GetChooseServerOk returns a tuple with the ChooseServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChooseServer

`func (o *Package) SetChooseServer(v bool)`

SetChooseServer sets ChooseServer field to given value.


### GetLimitExpires

`func (o *Package) GetLimitExpires() bool`

GetLimitExpires returns the LimitExpires field if non-nil, zero value otherwise.

### GetLimitExpiresOk

`func (o *Package) GetLimitExpiresOk() (*bool, bool)`

GetLimitExpiresOk returns a tuple with the LimitExpires field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitExpires

`func (o *Package) SetLimitExpires(v bool)`

SetLimitExpires sets LimitExpires field to given value.


### GetInheritCommands

`func (o *Package) GetInheritCommands() bool`

GetInheritCommands returns the InheritCommands field if non-nil, zero value otherwise.

### GetInheritCommandsOk

`func (o *Package) GetInheritCommandsOk() (*bool, bool)`

GetInheritCommandsOk returns a tuple with the InheritCommands field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInheritCommands

`func (o *Package) SetInheritCommands(v bool)`

SetInheritCommands sets InheritCommands field to given value.


### GetVariableGiftcard

`func (o *Package) GetVariableGiftcard() bool`

GetVariableGiftcard returns the VariableGiftcard field if non-nil, zero value otherwise.

### GetVariableGiftcardOk

`func (o *Package) GetVariableGiftcardOk() (*bool, bool)`

GetVariableGiftcardOk returns a tuple with the VariableGiftcard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariableGiftcard

`func (o *Package) SetVariableGiftcard(v bool)`

SetVariableGiftcard sets VariableGiftcard field to given value.


### GetDescription

`func (o *Package) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Package) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Package) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Package) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


