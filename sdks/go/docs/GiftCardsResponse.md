# GiftCardsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]GiftCard**](GiftCard.md) |  | 
**Meta** | Pointer to [**GiftCardsResponseMeta**](GiftCardsResponseMeta.md) |  | [optional] 

## Methods

### NewGiftCardsResponse

`func NewGiftCardsResponse(data []GiftCard, ) *GiftCardsResponse`

NewGiftCardsResponse instantiates a new GiftCardsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGiftCardsResponseWithDefaults

`func NewGiftCardsResponseWithDefaults() *GiftCardsResponse`

NewGiftCardsResponseWithDefaults instantiates a new GiftCardsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GiftCardsResponse) GetData() []GiftCard`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GiftCardsResponse) GetDataOk() (*[]GiftCard, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GiftCardsResponse) SetData(v []GiftCard)`

SetData sets Data field to given value.


### GetMeta

`func (o *GiftCardsResponse) GetMeta() GiftCardsResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GiftCardsResponse) GetMetaOk() (*GiftCardsResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GiftCardsResponse) SetMeta(v GiftCardsResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *GiftCardsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


