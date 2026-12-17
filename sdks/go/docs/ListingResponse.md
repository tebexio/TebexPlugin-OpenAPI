# ListingResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Categories** | [**[]ListingCategory**](ListingCategory.md) |  | 

## Methods

### NewListingResponse

`func NewListingResponse(categories []ListingCategory, ) *ListingResponse`

NewListingResponse instantiates a new ListingResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListingResponseWithDefaults

`func NewListingResponseWithDefaults() *ListingResponse`

NewListingResponseWithDefaults instantiates a new ListingResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategories

`func (o *ListingResponse) GetCategories() []ListingCategory`

GetCategories returns the Categories field if non-nil, zero value otherwise.

### GetCategoriesOk

`func (o *ListingResponse) GetCategoriesOk() (*[]ListingCategory, bool)`

GetCategoriesOk returns a tuple with the Categories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategories

`func (o *ListingResponse) SetCategories(v []ListingCategory)`

SetCategories sets Categories field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


