# BansResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]Ban**](Ban.md) |  | 

## Methods

### NewBansResponse

`func NewBansResponse(data []Ban, ) *BansResponse`

NewBansResponse instantiates a new BansResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBansResponseWithDefaults

`func NewBansResponseWithDefaults() *BansResponse`

NewBansResponseWithDefaults instantiates a new BansResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *BansResponse) GetData() []Ban`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *BansResponse) GetDataOk() (*[]Ban, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *BansResponse) SetData(v []Ban)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


