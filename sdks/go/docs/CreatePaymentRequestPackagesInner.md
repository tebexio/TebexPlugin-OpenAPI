# CreatePaymentRequestPackagesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** |  | 
**Options** | Pointer to **map[string]interface{}** | The package&#39;s options: &#x60;server&#x60;, &#x60;price&#x60;, &#x60;discord_id&#x60;, &#x60;quantity&#x60;, and any package variable by its identifier. Unknown keys are ignored. | [optional] 

## Methods

### NewCreatePaymentRequestPackagesInner

`func NewCreatePaymentRequestPackagesInner(id int64, ) *CreatePaymentRequestPackagesInner`

NewCreatePaymentRequestPackagesInner instantiates a new CreatePaymentRequestPackagesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePaymentRequestPackagesInnerWithDefaults

`func NewCreatePaymentRequestPackagesInnerWithDefaults() *CreatePaymentRequestPackagesInner`

NewCreatePaymentRequestPackagesInnerWithDefaults instantiates a new CreatePaymentRequestPackagesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreatePaymentRequestPackagesInner) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreatePaymentRequestPackagesInner) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreatePaymentRequestPackagesInner) SetId(v int64)`

SetId sets Id field to given value.


### GetOptions

`func (o *CreatePaymentRequestPackagesInner) GetOptions() map[string]interface{}`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CreatePaymentRequestPackagesInner) GetOptionsOk() (*map[string]interface{}, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CreatePaymentRequestPackagesInner) SetOptions(v map[string]interface{})`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CreatePaymentRequestPackagesInner) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


