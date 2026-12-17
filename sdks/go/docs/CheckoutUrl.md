# CheckoutUrl

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** |  | 
**Expires** | **string** | When the link expires (ISO 8601). | 
**Ident** | **NullableString** | The basket identifier, when a basket was created. | 

## Methods

### NewCheckoutUrl

`func NewCheckoutUrl(url string, expires string, ident NullableString, ) *CheckoutUrl`

NewCheckoutUrl instantiates a new CheckoutUrl object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCheckoutUrlWithDefaults

`func NewCheckoutUrlWithDefaults() *CheckoutUrl`

NewCheckoutUrlWithDefaults instantiates a new CheckoutUrl object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *CheckoutUrl) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CheckoutUrl) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CheckoutUrl) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetExpires

`func (o *CheckoutUrl) GetExpires() string`

GetExpires returns the Expires field if non-nil, zero value otherwise.

### GetExpiresOk

`func (o *CheckoutUrl) GetExpiresOk() (*string, bool)`

GetExpiresOk returns a tuple with the Expires field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpires

`func (o *CheckoutUrl) SetExpires(v string)`

SetExpires sets Expires field to given value.


### GetIdent

`func (o *CheckoutUrl) GetIdent() string`

GetIdent returns the Ident field if non-nil, zero value otherwise.

### GetIdentOk

`func (o *CheckoutUrl) GetIdentOk() (*string, bool)`

GetIdentOk returns a tuple with the Ident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdent

`func (o *CheckoutUrl) SetIdent(v string)`

SetIdent sets Ident field to given value.


### SetIdentNil

`func (o *CheckoutUrl) SetIdentNil(b bool)`

 SetIdentNil sets the value for Ident to be an explicit nil

### UnsetIdent
`func (o *CheckoutUrl) UnsetIdent()`

UnsetIdent ensures that no value is present for Ident, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


