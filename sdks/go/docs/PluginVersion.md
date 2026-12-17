# PluginVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | **string** |  | 
**Released** | **string** | When the version was released, as &#x60;Y-m-d\\TH:i:sO&#x60; (for example &#x60;2024-01-27T12:00:00+0000&#x60;). | 

## Methods

### NewPluginVersion

`func NewPluginVersion(version string, released string, ) *PluginVersion`

NewPluginVersion instantiates a new PluginVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPluginVersionWithDefaults

`func NewPluginVersionWithDefaults() *PluginVersion`

NewPluginVersionWithDefaults instantiates a new PluginVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *PluginVersion) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *PluginVersion) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *PluginVersion) SetVersion(v string)`

SetVersion sets Version field to given value.


### GetReleased

`func (o *PluginVersion) GetReleased() string`

GetReleased returns the Released field if non-nil, zero value otherwise.

### GetReleasedOk

`func (o *PluginVersion) GetReleasedOk() (*string, bool)`

GetReleasedOk returns a tuple with the Released field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleased

`func (o *PluginVersion) SetReleased(v string)`

SetReleased sets Released field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


