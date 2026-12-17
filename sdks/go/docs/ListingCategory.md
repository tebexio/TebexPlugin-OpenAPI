# ListingCategory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Order** | **int32** |  | 
**Name** | **string** |  | 
**OnlySubcategories** | **bool** | True when the category only shows its subcategories. | 
**Subcategories** | [**[]ListingSubcategory**](ListingSubcategory.md) |  | 
**Packages** | [**[]ListingPackage**](ListingPackage.md) |  | 
**GuiItem** | **interface{}** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

## Methods

### NewListingCategory

`func NewListingCategory(id int64, order int32, name string, onlySubcategories bool, subcategories []ListingSubcategory, packages []ListingPackage, guiItem interface{}, ) *ListingCategory`

NewListingCategory instantiates a new ListingCategory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListingCategoryWithDefaults

`func NewListingCategoryWithDefaults() *ListingCategory`

NewListingCategoryWithDefaults instantiates a new ListingCategory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ListingCategory) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListingCategory) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListingCategory) SetId(v int64)`

SetId sets Id field to given value.


### GetOrder

`func (o *ListingCategory) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *ListingCategory) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *ListingCategory) SetOrder(v int32)`

SetOrder sets Order field to given value.


### GetName

`func (o *ListingCategory) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListingCategory) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListingCategory) SetName(v string)`

SetName sets Name field to given value.


### GetOnlySubcategories

`func (o *ListingCategory) GetOnlySubcategories() bool`

GetOnlySubcategories returns the OnlySubcategories field if non-nil, zero value otherwise.

### GetOnlySubcategoriesOk

`func (o *ListingCategory) GetOnlySubcategoriesOk() (*bool, bool)`

GetOnlySubcategoriesOk returns a tuple with the OnlySubcategories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnlySubcategories

`func (o *ListingCategory) SetOnlySubcategories(v bool)`

SetOnlySubcategories sets OnlySubcategories field to given value.


### GetSubcategories

`func (o *ListingCategory) GetSubcategories() []ListingSubcategory`

GetSubcategories returns the Subcategories field if non-nil, zero value otherwise.

### GetSubcategoriesOk

`func (o *ListingCategory) GetSubcategoriesOk() (*[]ListingSubcategory, bool)`

GetSubcategoriesOk returns a tuple with the Subcategories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubcategories

`func (o *ListingCategory) SetSubcategories(v []ListingSubcategory)`

SetSubcategories sets Subcategories field to given value.


### GetPackages

`func (o *ListingCategory) GetPackages() []ListingPackage`

GetPackages returns the Packages field if non-nil, zero value otherwise.

### GetPackagesOk

`func (o *ListingCategory) GetPackagesOk() (*[]ListingPackage, bool)`

GetPackagesOk returns a tuple with the Packages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackages

`func (o *ListingCategory) SetPackages(v []ListingPackage)`

SetPackages sets Packages field to given value.


### GetGuiItem

`func (o *ListingCategory) GetGuiItem() interface{}`

GetGuiItem returns the GuiItem field if non-nil, zero value otherwise.

### GetGuiItemOk

`func (o *ListingCategory) GetGuiItemOk() (*interface{}, bool)`

GetGuiItemOk returns a tuple with the GuiItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuiItem

`func (o *ListingCategory) SetGuiItem(v interface{})`

SetGuiItem sets GuiItem field to given value.


### SetGuiItemNil

`func (o *ListingCategory) SetGuiItemNil(b bool)`

 SetGuiItemNil sets the value for GuiItem to be an explicit nil

### UnsetGuiItem
`func (o *ListingCategory) UnsetGuiItem()`

UnsetGuiItem ensures that no value is present for GuiItem, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


