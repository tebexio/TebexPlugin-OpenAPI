# DuePlayersResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExecuteOffline** | **bool** | True when there are offline commands to fetch. | 
**NextCheck** | **int32** | Seconds to wait before calling &#x60;GET /queue&#x60; again (120 on the free plan, otherwise 60). | 
**More** | **bool** | Always false. | 

## Methods

### NewDuePlayersResponseMeta

`func NewDuePlayersResponseMeta(executeOffline bool, nextCheck int32, more bool, ) *DuePlayersResponseMeta`

NewDuePlayersResponseMeta instantiates a new DuePlayersResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDuePlayersResponseMetaWithDefaults

`func NewDuePlayersResponseMetaWithDefaults() *DuePlayersResponseMeta`

NewDuePlayersResponseMetaWithDefaults instantiates a new DuePlayersResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExecuteOffline

`func (o *DuePlayersResponseMeta) GetExecuteOffline() bool`

GetExecuteOffline returns the ExecuteOffline field if non-nil, zero value otherwise.

### GetExecuteOfflineOk

`func (o *DuePlayersResponseMeta) GetExecuteOfflineOk() (*bool, bool)`

GetExecuteOfflineOk returns a tuple with the ExecuteOffline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExecuteOffline

`func (o *DuePlayersResponseMeta) SetExecuteOffline(v bool)`

SetExecuteOffline sets ExecuteOffline field to given value.


### GetNextCheck

`func (o *DuePlayersResponseMeta) GetNextCheck() int32`

GetNextCheck returns the NextCheck field if non-nil, zero value otherwise.

### GetNextCheckOk

`func (o *DuePlayersResponseMeta) GetNextCheckOk() (*int32, bool)`

GetNextCheckOk returns a tuple with the NextCheck field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCheck

`func (o *DuePlayersResponseMeta) SetNextCheck(v int32)`

SetNextCheck sets NextCheck field to given value.


### GetMore

`func (o *DuePlayersResponseMeta) GetMore() bool`

GetMore returns the More field if non-nil, zero value otherwise.

### GetMoreOk

`func (o *DuePlayersResponseMeta) GetMoreOk() (*bool, bool)`

GetMoreOk returns a tuple with the More field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMore

`func (o *DuePlayersResponseMeta) SetMore(v bool)`

SetMore sets More field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


