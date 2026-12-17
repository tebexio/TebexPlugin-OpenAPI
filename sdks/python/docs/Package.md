# Package


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**name** | **str** |  | 
**image** | **object** | The image URL (a string), or &#x60;false&#x60; when there is no image. | 
**price** | **float** |  | 
**expiry_length** | **int** | How long the package lasts, in &#x60;expiry_period&#x60; units. 0 when it does not expire. | 
**expiry_period** | **str** |  | 
**type** | **str** |  | 
**category** | [**PackageCategory**](PackageCategory.md) |  | 
**global_limit** | **int** | How many times the package can be bought by anyone per &#x60;global_limit_period&#x60;. 0 for no limit. | 
**global_limit_period** | [**LimitPeriod**](LimitPeriod.md) |  | 
**user_limit** | **int** | How many times one player can buy the package per &#x60;user_limit_period&#x60;. 0 for no limit. | 
**user_limit_period** | [**LimitPeriod**](LimitPeriod.md) |  | 
**servers** | [**List[ServerInfo]**](ServerInfo.md) | The game servers the package&#39;s commands run on. | 
**required_packages** | **List[int]** | Packages the player must own before buying this one. | 
**require_any** | **bool** | True when owning any one of &#x60;required_packages&#x60; is enough. | 
**create_giftcard** | **object** | The value of the gift card the package creates (a number), or &#x60;false&#x60; when it creates none. | 
**show_until** | **str** | When the package is removed from the store, or null. | 
**gui_item** | **str** |  | 
**disabled** | **bool** |  | 
**disable_quantity** | **bool** |  | 
**custom_price** | **bool** |  | 
**choose_server** | **bool** |  | 
**limit_expires** | **bool** |  | 
**inherit_commands** | **bool** |  | 
**variable_giftcard** | **bool** |  | 
**description** | **str** | The package description. Only present when &#x60;verbose&#x60; is set on &#x60;GET /packages&#x60;. | [optional] 

## Example

```python
from TebexPlugin.models.package import Package

# TODO update the JSON string below
json = "{}"
# create an instance of Package from a JSON string
package_instance = Package.from_json(json)
# print the JSON string representation of the object
print(Package.to_json())

# convert the object into a dict
package_dict = package_instance.to_dict()
# create an instance of Package from a dict
package_from_dict = Package.from_dict(package_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


