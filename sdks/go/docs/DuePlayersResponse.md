# DuePlayersResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Meta** | [**DuePlayersResponseMeta**](DuePlayersResponseMeta.md) |  | 
**Players** | [**[]DuePlayer**](DuePlayer.md) |  | 

## Methods

### NewDuePlayersResponse

`func NewDuePlayersResponse(meta DuePlayersResponseMeta, players []DuePlayer, ) *DuePlayersResponse`

NewDuePlayersResponse instantiates a new DuePlayersResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDuePlayersResponseWithDefaults

`func NewDuePlayersResponseWithDefaults() *DuePlayersResponse`

NewDuePlayersResponseWithDefaults instantiates a new DuePlayersResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMeta

`func (o *DuePlayersResponse) GetMeta() DuePlayersResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *DuePlayersResponse) GetMetaOk() (*DuePlayersResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *DuePlayersResponse) SetMeta(v DuePlayersResponseMeta)`

SetMeta sets Meta field to given value.


### GetPlayers

`func (o *DuePlayersResponse) GetPlayers() []DuePlayer`

GetPlayers returns the Players field if non-nil, zero value otherwise.

### GetPlayersOk

`func (o *DuePlayersResponse) GetPlayersOk() (*[]DuePlayer, bool)`

GetPlayersOk returns a tuple with the Players field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayers

`func (o *DuePlayersResponse) SetPlayers(v []DuePlayer)`

SetPlayers sets Players field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


