# CheckoutRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PackageId** | Pointer to **int64** | The package to put in the basket. Used when &#x60;category_id&#x60; is not given. | [optional] 
**CategoryId** | Pointer to **int64** | The category to open instead of a package. | [optional] 
**Username** | Pointer to **string** | The player&#39;s username. | [optional] 
**UsernameId** | Pointer to **string** | The player&#39;s platform ID. Used when &#x60;username&#x60; is not given. | [optional] 

## Methods

### NewCheckoutRequest

`func NewCheckoutRequest() *CheckoutRequest`

NewCheckoutRequest instantiates a new CheckoutRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCheckoutRequestWithDefaults

`func NewCheckoutRequestWithDefaults() *CheckoutRequest`

NewCheckoutRequestWithDefaults instantiates a new CheckoutRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPackageId

`func (o *CheckoutRequest) GetPackageId() int64`

GetPackageId returns the PackageId field if non-nil, zero value otherwise.

### GetPackageIdOk

`func (o *CheckoutRequest) GetPackageIdOk() (*int64, bool)`

GetPackageIdOk returns a tuple with the PackageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackageId

`func (o *CheckoutRequest) SetPackageId(v int64)`

SetPackageId sets PackageId field to given value.

### HasPackageId

`func (o *CheckoutRequest) HasPackageId() bool`

HasPackageId returns a boolean if a field has been set.

### GetCategoryId

`func (o *CheckoutRequest) GetCategoryId() int64`

GetCategoryId returns the CategoryId field if non-nil, zero value otherwise.

### GetCategoryIdOk

`func (o *CheckoutRequest) GetCategoryIdOk() (*int64, bool)`

GetCategoryIdOk returns a tuple with the CategoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategoryId

`func (o *CheckoutRequest) SetCategoryId(v int64)`

SetCategoryId sets CategoryId field to given value.

### HasCategoryId

`func (o *CheckoutRequest) HasCategoryId() bool`

HasCategoryId returns a boolean if a field has been set.

### GetUsername

`func (o *CheckoutRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CheckoutRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CheckoutRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *CheckoutRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetUsernameId

`func (o *CheckoutRequest) GetUsernameId() string`

GetUsernameId returns the UsernameId field if non-nil, zero value otherwise.

### GetUsernameIdOk

`func (o *CheckoutRequest) GetUsernameIdOk() (*string, bool)`

GetUsernameIdOk returns a tuple with the UsernameId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsernameId

`func (o *CheckoutRequest) SetUsernameId(v string)`

SetUsernameId sets UsernameId field to given value.

### HasUsernameId

`func (o *CheckoutRequest) HasUsernameId() bool`

HasUsernameId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


