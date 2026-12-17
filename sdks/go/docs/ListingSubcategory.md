# ListingSubcategory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Order** | **int32** |  | 
**Name** | **string** |  | 
**Packages** | [**[]ListingPackage**](ListingPackage.md) |  | 
**GuiItem** | **interface{}** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

## Methods

### NewListingSubcategory

`func NewListingSubcategory(id int64, order int32, name string, packages []ListingPackage, guiItem interface{}, ) *ListingSubcategory`

NewListingSubcategory instantiates a new ListingSubcategory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListingSubcategoryWithDefaults

`func NewListingSubcategoryWithDefaults() *ListingSubcategory`

NewListingSubcategoryWithDefaults instantiates a new ListingSubcategory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ListingSubcategory) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListingSubcategory) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListingSubcategory) SetId(v int64)`

SetId sets Id field to given value.


### GetOrder

`func (o *ListingSubcategory) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *ListingSubcategory) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *ListingSubcategory) SetOrder(v int32)`

SetOrder sets Order field to given value.


### GetName

`func (o *ListingSubcategory) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListingSubcategory) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListingSubcategory) SetName(v string)`

SetName sets Name field to given value.


### GetPackages

`func (o *ListingSubcategory) GetPackages() []ListingPackage`

GetPackages returns the Packages field if non-nil, zero value otherwise.

### GetPackagesOk

`func (o *ListingSubcategory) GetPackagesOk() (*[]ListingPackage, bool)`

GetPackagesOk returns a tuple with the Packages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackages

`func (o *ListingSubcategory) SetPackages(v []ListingPackage)`

SetPackages sets Packages field to given value.


### GetGuiItem

`func (o *ListingSubcategory) GetGuiItem() interface{}`

GetGuiItem returns the GuiItem field if non-nil, zero value otherwise.

### GetGuiItemOk

`func (o *ListingSubcategory) GetGuiItemOk() (*interface{}, bool)`

GetGuiItemOk returns a tuple with the GuiItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuiItem

`func (o *ListingSubcategory) SetGuiItem(v interface{})`

SetGuiItem sets GuiItem field to given value.


### SetGuiItemNil

`func (o *ListingSubcategory) SetGuiItemNil(b bool)`

 SetGuiItemNil sets the value for GuiItem to be an explicit nil

### UnsetGuiItem
`func (o *ListingSubcategory) UnsetGuiItem()`

UnsetGuiItem ensures that no value is present for GuiItem, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


