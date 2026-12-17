# CouponsPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pagination** | [**Pagination**](Pagination.md) |  | 
**Data** | [**[]Coupon**](Coupon.md) |  | 

## Methods

### NewCouponsPage

`func NewCouponsPage(pagination Pagination, data []Coupon, ) *CouponsPage`

NewCouponsPage instantiates a new CouponsPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCouponsPageWithDefaults

`func NewCouponsPageWithDefaults() *CouponsPage`

NewCouponsPageWithDefaults instantiates a new CouponsPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPagination

`func (o *CouponsPage) GetPagination() Pagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *CouponsPage) GetPaginationOk() (*Pagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *CouponsPage) SetPagination(v Pagination)`

SetPagination sets Pagination field to given value.


### GetData

`func (o *CouponsPage) GetData() []Coupon`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CouponsPage) GetDataOk() (*[]Coupon, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CouponsPage) SetData(v []Coupon)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


