# ListingPackage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Order** | **int32** |  | 
**Name** | **string** |  | 
**Price** | **string** | The full price before any sale, with two decimal places. | 
**Sale** | [**ListingPackageSale**](ListingPackageSale.md) |  | 
**Image** | **interface{}** | The image URL (a string), or &#x60;false&#x60; when there is no image. | 
**GuiItem** | **interface{}** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

## Methods

### NewListingPackage

`func NewListingPackage(id int64, order int32, name string, price string, sale ListingPackageSale, image interface{}, guiItem interface{}, ) *ListingPackage`

NewListingPackage instantiates a new ListingPackage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListingPackageWithDefaults

`func NewListingPackageWithDefaults() *ListingPackage`

NewListingPackageWithDefaults instantiates a new ListingPackage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ListingPackage) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListingPackage) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListingPackage) SetId(v int64)`

SetId sets Id field to given value.


### GetOrder

`func (o *ListingPackage) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *ListingPackage) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *ListingPackage) SetOrder(v int32)`

SetOrder sets Order field to given value.


### GetName

`func (o *ListingPackage) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListingPackage) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListingPackage) SetName(v string)`

SetName sets Name field to given value.


### GetPrice

`func (o *ListingPackage) GetPrice() string`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *ListingPackage) GetPriceOk() (*string, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *ListingPackage) SetPrice(v string)`

SetPrice sets Price field to given value.


### GetSale

`func (o *ListingPackage) GetSale() ListingPackageSale`

GetSale returns the Sale field if non-nil, zero value otherwise.

### GetSaleOk

`func (o *ListingPackage) GetSaleOk() (*ListingPackageSale, bool)`

GetSaleOk returns a tuple with the Sale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSale

`func (o *ListingPackage) SetSale(v ListingPackageSale)`

SetSale sets Sale field to given value.


### GetImage

`func (o *ListingPackage) GetImage() interface{}`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *ListingPackage) GetImageOk() (*interface{}, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *ListingPackage) SetImage(v interface{})`

SetImage sets Image field to given value.


### SetImageNil

`func (o *ListingPackage) SetImageNil(b bool)`

 SetImageNil sets the value for Image to be an explicit nil

### UnsetImage
`func (o *ListingPackage) UnsetImage()`

UnsetImage ensures that no value is present for Image, not even an explicit nil
### GetGuiItem

`func (o *ListingPackage) GetGuiItem() interface{}`

GetGuiItem returns the GuiItem field if non-nil, zero value otherwise.

### GetGuiItemOk

`func (o *ListingPackage) GetGuiItemOk() (*interface{}, bool)`

GetGuiItemOk returns a tuple with the GuiItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuiItem

`func (o *ListingPackage) SetGuiItem(v interface{})`

SetGuiItem sets GuiItem field to given value.


### SetGuiItemNil

`func (o *ListingPackage) SetGuiItemNil(b bool)`

 SetGuiItemNil sets the value for GuiItem to be an explicit nil

### UnsetGuiItem
`func (o *ListingPackage) UnsetGuiItem()`

UnsetGuiItem ensures that no value is present for GuiItem, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


