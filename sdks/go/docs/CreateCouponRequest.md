# CreateCouponRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** |  | 
**EffectiveOn** | **string** | What the coupon applies to. &#x60;cart&#x60;, &#x60;package&#x60; and &#x60;category&#x60; are also accepted. | 
**Packages** | Pointer to **[]int64** | The package IDs, when &#x60;effective_on&#x60; is &#x60;packages&#x60;. | [optional] 
**Categories** | Pointer to **[]int64** | The category IDs, when &#x60;effective_on&#x60; is &#x60;categories&#x60;. | [optional] 
**DiscountType** | **string** | &#x60;value&#x60; is also accepted for &#x60;amount&#x60;. | 
**DiscountPercentage** | Pointer to **float32** |  | [optional] 
**DiscountAmount** | Pointer to **float32** |  | [optional] 
**RedeemUnlimited** | Pointer to **string** | &#x60;\&quot;true\&quot;&#x60; for no usage limit; then &#x60;expire_limit&#x60; is ignored. | [optional] 
**ExpireLimit** | Pointer to **int32** | How many times the coupon can be used. Defaults to 1. | [optional] 
**ExpireNever** | Pointer to **string** | &#x60;\&quot;true\&quot;&#x60; for a coupon that never expires; then &#x60;expire_date&#x60; is ignored. | [optional] 
**ExpireDate** | Pointer to **string** | When the coupon expires, in UTC. Any date PHP can parse. | [optional] 
**StartDate** | Pointer to **string** | When the coupon starts, in UTC. Any date PHP can parse. | [optional] 
**BasketType** | Pointer to **string** |  | [optional] [default to "single"]
**Minimum** | Pointer to **float32** | The minimum basket value. Defaults to 1. | [optional] 
**RedeemLimit** | Pointer to **int32** | How many times one player can use the coupon. 0 for no limit. | [optional] 
**DiscountApplicationMethod** | Pointer to **int32** | How the discount is applied. Defaults to 0. | [optional] 
**Note** | Pointer to **string** |  | [optional] 
**Username** | Pointer to **string** | Restrict the coupon to one player (username or platform ID). | [optional] 

## Methods

### NewCreateCouponRequest

`func NewCreateCouponRequest(code string, effectiveOn string, discountType string, ) *CreateCouponRequest`

NewCreateCouponRequest instantiates a new CreateCouponRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateCouponRequestWithDefaults

`func NewCreateCouponRequestWithDefaults() *CreateCouponRequest`

NewCreateCouponRequestWithDefaults instantiates a new CreateCouponRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *CreateCouponRequest) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *CreateCouponRequest) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *CreateCouponRequest) SetCode(v string)`

SetCode sets Code field to given value.


### GetEffectiveOn

`func (o *CreateCouponRequest) GetEffectiveOn() string`

GetEffectiveOn returns the EffectiveOn field if non-nil, zero value otherwise.

### GetEffectiveOnOk

`func (o *CreateCouponRequest) GetEffectiveOnOk() (*string, bool)`

GetEffectiveOnOk returns a tuple with the EffectiveOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveOn

`func (o *CreateCouponRequest) SetEffectiveOn(v string)`

SetEffectiveOn sets EffectiveOn field to given value.


### GetPackages

`func (o *CreateCouponRequest) GetPackages() []int64`

GetPackages returns the Packages field if non-nil, zero value otherwise.

### GetPackagesOk

`func (o *CreateCouponRequest) GetPackagesOk() (*[]int64, bool)`

GetPackagesOk returns a tuple with the Packages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackages

`func (o *CreateCouponRequest) SetPackages(v []int64)`

SetPackages sets Packages field to given value.

### HasPackages

`func (o *CreateCouponRequest) HasPackages() bool`

HasPackages returns a boolean if a field has been set.

### GetCategories

`func (o *CreateCouponRequest) GetCategories() []int64`

GetCategories returns the Categories field if non-nil, zero value otherwise.

### GetCategoriesOk

`func (o *CreateCouponRequest) GetCategoriesOk() (*[]int64, bool)`

GetCategoriesOk returns a tuple with the Categories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategories

`func (o *CreateCouponRequest) SetCategories(v []int64)`

SetCategories sets Categories field to given value.

### HasCategories

`func (o *CreateCouponRequest) HasCategories() bool`

HasCategories returns a boolean if a field has been set.

### GetDiscountType

`func (o *CreateCouponRequest) GetDiscountType() string`

GetDiscountType returns the DiscountType field if non-nil, zero value otherwise.

### GetDiscountTypeOk

`func (o *CreateCouponRequest) GetDiscountTypeOk() (*string, bool)`

GetDiscountTypeOk returns a tuple with the DiscountType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountType

`func (o *CreateCouponRequest) SetDiscountType(v string)`

SetDiscountType sets DiscountType field to given value.


### GetDiscountPercentage

`func (o *CreateCouponRequest) GetDiscountPercentage() float32`

GetDiscountPercentage returns the DiscountPercentage field if non-nil, zero value otherwise.

### GetDiscountPercentageOk

`func (o *CreateCouponRequest) GetDiscountPercentageOk() (*float32, bool)`

GetDiscountPercentageOk returns a tuple with the DiscountPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountPercentage

`func (o *CreateCouponRequest) SetDiscountPercentage(v float32)`

SetDiscountPercentage sets DiscountPercentage field to given value.

### HasDiscountPercentage

`func (o *CreateCouponRequest) HasDiscountPercentage() bool`

HasDiscountPercentage returns a boolean if a field has been set.

### GetDiscountAmount

`func (o *CreateCouponRequest) GetDiscountAmount() float32`

GetDiscountAmount returns the DiscountAmount field if non-nil, zero value otherwise.

### GetDiscountAmountOk

`func (o *CreateCouponRequest) GetDiscountAmountOk() (*float32, bool)`

GetDiscountAmountOk returns a tuple with the DiscountAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountAmount

`func (o *CreateCouponRequest) SetDiscountAmount(v float32)`

SetDiscountAmount sets DiscountAmount field to given value.

### HasDiscountAmount

`func (o *CreateCouponRequest) HasDiscountAmount() bool`

HasDiscountAmount returns a boolean if a field has been set.

### GetRedeemUnlimited

`func (o *CreateCouponRequest) GetRedeemUnlimited() string`

GetRedeemUnlimited returns the RedeemUnlimited field if non-nil, zero value otherwise.

### GetRedeemUnlimitedOk

`func (o *CreateCouponRequest) GetRedeemUnlimitedOk() (*string, bool)`

GetRedeemUnlimitedOk returns a tuple with the RedeemUnlimited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedeemUnlimited

`func (o *CreateCouponRequest) SetRedeemUnlimited(v string)`

SetRedeemUnlimited sets RedeemUnlimited field to given value.

### HasRedeemUnlimited

`func (o *CreateCouponRequest) HasRedeemUnlimited() bool`

HasRedeemUnlimited returns a boolean if a field has been set.

### GetExpireLimit

`func (o *CreateCouponRequest) GetExpireLimit() int32`

GetExpireLimit returns the ExpireLimit field if non-nil, zero value otherwise.

### GetExpireLimitOk

`func (o *CreateCouponRequest) GetExpireLimitOk() (*int32, bool)`

GetExpireLimitOk returns a tuple with the ExpireLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireLimit

`func (o *CreateCouponRequest) SetExpireLimit(v int32)`

SetExpireLimit sets ExpireLimit field to given value.

### HasExpireLimit

`func (o *CreateCouponRequest) HasExpireLimit() bool`

HasExpireLimit returns a boolean if a field has been set.

### GetExpireNever

`func (o *CreateCouponRequest) GetExpireNever() string`

GetExpireNever returns the ExpireNever field if non-nil, zero value otherwise.

### GetExpireNeverOk

`func (o *CreateCouponRequest) GetExpireNeverOk() (*string, bool)`

GetExpireNeverOk returns a tuple with the ExpireNever field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireNever

`func (o *CreateCouponRequest) SetExpireNever(v string)`

SetExpireNever sets ExpireNever field to given value.

### HasExpireNever

`func (o *CreateCouponRequest) HasExpireNever() bool`

HasExpireNever returns a boolean if a field has been set.

### GetExpireDate

`func (o *CreateCouponRequest) GetExpireDate() string`

GetExpireDate returns the ExpireDate field if non-nil, zero value otherwise.

### GetExpireDateOk

`func (o *CreateCouponRequest) GetExpireDateOk() (*string, bool)`

GetExpireDateOk returns a tuple with the ExpireDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireDate

`func (o *CreateCouponRequest) SetExpireDate(v string)`

SetExpireDate sets ExpireDate field to given value.

### HasExpireDate

`func (o *CreateCouponRequest) HasExpireDate() bool`

HasExpireDate returns a boolean if a field has been set.

### GetStartDate

`func (o *CreateCouponRequest) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *CreateCouponRequest) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *CreateCouponRequest) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *CreateCouponRequest) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.

### GetBasketType

`func (o *CreateCouponRequest) GetBasketType() string`

GetBasketType returns the BasketType field if non-nil, zero value otherwise.

### GetBasketTypeOk

`func (o *CreateCouponRequest) GetBasketTypeOk() (*string, bool)`

GetBasketTypeOk returns a tuple with the BasketType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasketType

`func (o *CreateCouponRequest) SetBasketType(v string)`

SetBasketType sets BasketType field to given value.

### HasBasketType

`func (o *CreateCouponRequest) HasBasketType() bool`

HasBasketType returns a boolean if a field has been set.

### GetMinimum

`func (o *CreateCouponRequest) GetMinimum() float32`

GetMinimum returns the Minimum field if non-nil, zero value otherwise.

### GetMinimumOk

`func (o *CreateCouponRequest) GetMinimumOk() (*float32, bool)`

GetMinimumOk returns a tuple with the Minimum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimum

`func (o *CreateCouponRequest) SetMinimum(v float32)`

SetMinimum sets Minimum field to given value.

### HasMinimum

`func (o *CreateCouponRequest) HasMinimum() bool`

HasMinimum returns a boolean if a field has been set.

### GetRedeemLimit

`func (o *CreateCouponRequest) GetRedeemLimit() int32`

GetRedeemLimit returns the RedeemLimit field if non-nil, zero value otherwise.

### GetRedeemLimitOk

`func (o *CreateCouponRequest) GetRedeemLimitOk() (*int32, bool)`

GetRedeemLimitOk returns a tuple with the RedeemLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedeemLimit

`func (o *CreateCouponRequest) SetRedeemLimit(v int32)`

SetRedeemLimit sets RedeemLimit field to given value.

### HasRedeemLimit

`func (o *CreateCouponRequest) HasRedeemLimit() bool`

HasRedeemLimit returns a boolean if a field has been set.

### GetDiscountApplicationMethod

`func (o *CreateCouponRequest) GetDiscountApplicationMethod() int32`

GetDiscountApplicationMethod returns the DiscountApplicationMethod field if non-nil, zero value otherwise.

### GetDiscountApplicationMethodOk

`func (o *CreateCouponRequest) GetDiscountApplicationMethodOk() (*int32, bool)`

GetDiscountApplicationMethodOk returns a tuple with the DiscountApplicationMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountApplicationMethod

`func (o *CreateCouponRequest) SetDiscountApplicationMethod(v int32)`

SetDiscountApplicationMethod sets DiscountApplicationMethod field to given value.

### HasDiscountApplicationMethod

`func (o *CreateCouponRequest) HasDiscountApplicationMethod() bool`

HasDiscountApplicationMethod returns a boolean if a field has been set.

### GetNote

`func (o *CreateCouponRequest) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CreateCouponRequest) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CreateCouponRequest) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *CreateCouponRequest) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetUsername

`func (o *CreateCouponRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CreateCouponRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CreateCouponRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *CreateCouponRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


