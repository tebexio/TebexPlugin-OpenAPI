# OnlineCommandsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Player** | [**OnlineCommandsResponsePlayer**](OnlineCommandsResponsePlayer.md) |  | 
**Commands** | [**[]OnlineCommand**](OnlineCommand.md) |  | 

## Methods

### NewOnlineCommandsResponse

`func NewOnlineCommandsResponse(player OnlineCommandsResponsePlayer, commands []OnlineCommand, ) *OnlineCommandsResponse`

NewOnlineCommandsResponse instantiates a new OnlineCommandsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnlineCommandsResponseWithDefaults

`func NewOnlineCommandsResponseWithDefaults() *OnlineCommandsResponse`

NewOnlineCommandsResponseWithDefaults instantiates a new OnlineCommandsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlayer

`func (o *OnlineCommandsResponse) GetPlayer() OnlineCommandsResponsePlayer`

GetPlayer returns the Player field if non-nil, zero value otherwise.

### GetPlayerOk

`func (o *OnlineCommandsResponse) GetPlayerOk() (*OnlineCommandsResponsePlayer, bool)`

GetPlayerOk returns a tuple with the Player field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayer

`func (o *OnlineCommandsResponse) SetPlayer(v OnlineCommandsResponsePlayer)`

SetPlayer sets Player field to given value.


### GetCommands

`func (o *OnlineCommandsResponse) GetCommands() []OnlineCommand`

GetCommands returns the Commands field if non-nil, zero value otherwise.

### GetCommandsOk

`func (o *OnlineCommandsResponse) GetCommandsOk() (*[]OnlineCommand, bool)`

GetCommandsOk returns a tuple with the Commands field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommands

`func (o *OnlineCommandsResponse) SetCommands(v []OnlineCommand)`

SetCommands sets Commands field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


