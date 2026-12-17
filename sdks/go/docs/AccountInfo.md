# AccountInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Domain** | **string** | The webstore&#39;s URL. | 
**Name** | **string** |  | 
**Currency** | [**Currency**](Currency.md) |  | 
**OnlineMode** | **bool** | Whether the store checks usernames with the platform. | 
**GameType** | **string** | The store&#39;s game type. Offline and Geyser Minecraft stores return &#x60;Minecraft (Offline/Geyser)&#x60;. | 
**LogEvents** | **bool** | Always true. | 
**PublicToken** | **string** | The webstore&#39;s public token, as used by the Headless API. | 

## Methods

### NewAccountInfo

`func NewAccountInfo(id int64, domain string, name string, currency Currency, onlineMode bool, gameType string, logEvents bool, publicToken string, ) *AccountInfo`

NewAccountInfo instantiates a new AccountInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountInfoWithDefaults

`func NewAccountInfoWithDefaults() *AccountInfo`

NewAccountInfoWithDefaults instantiates a new AccountInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AccountInfo) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AccountInfo) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AccountInfo) SetId(v int64)`

SetId sets Id field to given value.


### GetDomain

`func (o *AccountInfo) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *AccountInfo) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *AccountInfo) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetName

`func (o *AccountInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AccountInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AccountInfo) SetName(v string)`

SetName sets Name field to given value.


### GetCurrency

`func (o *AccountInfo) GetCurrency() Currency`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *AccountInfo) GetCurrencyOk() (*Currency, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *AccountInfo) SetCurrency(v Currency)`

SetCurrency sets Currency field to given value.


### GetOnlineMode

`func (o *AccountInfo) GetOnlineMode() bool`

GetOnlineMode returns the OnlineMode field if non-nil, zero value otherwise.

### GetOnlineModeOk

`func (o *AccountInfo) GetOnlineModeOk() (*bool, bool)`

GetOnlineModeOk returns a tuple with the OnlineMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnlineMode

`func (o *AccountInfo) SetOnlineMode(v bool)`

SetOnlineMode sets OnlineMode field to given value.


### GetGameType

`func (o *AccountInfo) GetGameType() string`

GetGameType returns the GameType field if non-nil, zero value otherwise.

### GetGameTypeOk

`func (o *AccountInfo) GetGameTypeOk() (*string, bool)`

GetGameTypeOk returns a tuple with the GameType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGameType

`func (o *AccountInfo) SetGameType(v string)`

SetGameType sets GameType field to given value.


### GetLogEvents

`func (o *AccountInfo) GetLogEvents() bool`

GetLogEvents returns the LogEvents field if non-nil, zero value otherwise.

### GetLogEventsOk

`func (o *AccountInfo) GetLogEventsOk() (*bool, bool)`

GetLogEventsOk returns a tuple with the LogEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogEvents

`func (o *AccountInfo) SetLogEvents(v bool)`

SetLogEvents sets LogEvents field to given value.


### GetPublicToken

`func (o *AccountInfo) GetPublicToken() string`

GetPublicToken returns the PublicToken field if non-nil, zero value otherwise.

### GetPublicTokenOk

`func (o *AccountInfo) GetPublicTokenOk() (*string, bool)`

GetPublicTokenOk returns a tuple with the PublicToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicToken

`func (o *AccountInfo) SetPublicToken(v string)`

SetPublicToken sets PublicToken field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


