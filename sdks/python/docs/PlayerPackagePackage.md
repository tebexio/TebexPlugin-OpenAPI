# PlayerPackagePackage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**name** | **str** |  | 

## Example

```python
from TebexPlugin.models.player_package_package import PlayerPackagePackage

# TODO update the JSON string below
json = "{}"
# create an instance of PlayerPackagePackage from a JSON string
player_package_package_instance = PlayerPackagePackage.from_json(json)
# print the JSON string representation of the object
print(PlayerPackagePackage.to_json())

# convert the object into a dict
player_package_package_dict = player_package_package_instance.to_dict()
# create an instance of PlayerPackagePackage from a dict
player_package_package_from_dict = PlayerPackagePackage.from_dict(player_package_package_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


