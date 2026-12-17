# GiftCardsResponseMetaPagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | **int32** |  | 
**Count** | **int32** |  | 
**PerPage** | **int32** |  | 
**CurrentPage** | **int32** |  | 
**TotalPages** | **int32** |  | 
**Links** | **interface{}** | &#x60;previous&#x60; and &#x60;next&#x60; page URLs when there are any (an object); an empty array &#x60;[]&#x60; otherwise. | 

## Methods

### NewGiftCardsResponseMetaPagination

`func NewGiftCardsResponseMetaPagination(total int32, count int32, perPage int32, currentPage int32, totalPages int32, links interface{}, ) *GiftCardsResponseMetaPagination`

NewGiftCardsResponseMetaPagination instantiates a new GiftCardsResponseMetaPagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGiftCardsResponseMetaPaginationWithDefaults

`func NewGiftCardsResponseMetaPaginationWithDefaults() *GiftCardsResponseMetaPagination`

NewGiftCardsResponseMetaPaginationWithDefaults instantiates a new GiftCardsResponseMetaPagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *GiftCardsResponseMetaPagination) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *GiftCardsResponseMetaPagination) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *GiftCardsResponseMetaPagination) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetCount

`func (o *GiftCardsResponseMetaPagination) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *GiftCardsResponseMetaPagination) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *GiftCardsResponseMetaPagination) SetCount(v int32)`

SetCount sets Count field to given value.


### GetPerPage

`func (o *GiftCardsResponseMetaPagination) GetPerPage() int32`

GetPerPage returns the PerPage field if non-nil, zero value otherwise.

### GetPerPageOk

`func (o *GiftCardsResponseMetaPagination) GetPerPageOk() (*int32, bool)`

GetPerPageOk returns a tuple with the PerPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerPage

`func (o *GiftCardsResponseMetaPagination) SetPerPage(v int32)`

SetPerPage sets PerPage field to given value.


### GetCurrentPage

`func (o *GiftCardsResponseMetaPagination) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *GiftCardsResponseMetaPagination) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *GiftCardsResponseMetaPagination) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.


### GetTotalPages

`func (o *GiftCardsResponseMetaPagination) GetTotalPages() int32`

GetTotalPages returns the TotalPages field if non-nil, zero value otherwise.

### GetTotalPagesOk

`func (o *GiftCardsResponseMetaPagination) GetTotalPagesOk() (*int32, bool)`

GetTotalPagesOk returns a tuple with the TotalPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalPages

`func (o *GiftCardsResponseMetaPagination) SetTotalPages(v int32)`

SetTotalPages sets TotalPages field to given value.


### GetLinks

`func (o *GiftCardsResponseMetaPagination) GetLinks() interface{}`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *GiftCardsResponseMetaPagination) GetLinksOk() (*interface{}, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *GiftCardsResponseMetaPagination) SetLinks(v interface{})`

SetLinks sets Links field to given value.


### SetLinksNil

`func (o *GiftCardsResponseMetaPagination) SetLinksNil(b bool)`

 SetLinksNil sets the value for Links to be an explicit nil

### UnsetLinks
`func (o *GiftCardsResponseMetaPagination) UnsetLinks()`

UnsetLinks ensures that no value is present for Links, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


