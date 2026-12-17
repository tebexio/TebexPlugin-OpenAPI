# PlayerPackage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**txn_id** | **str** |  | 
**var_date** | **str** | When the payment was made (ISO 8601). | 
**quantity** | **int** |  | 
**package** | [**PlayerPackagePackage**](PlayerPackagePackage.md) |  | 

## Example

```python
from TebexPlugin.models.player_package import PlayerPackage

# TODO update the JSON string below
json = "{}"
# create an instance of PlayerPackage from a JSON string
player_package_instance = PlayerPackage.from_json(json)
# print the JSON string representation of the object
print(PlayerPackage.to_json())

# convert the object into a dict
player_package_dict = player_package_instance.to_dict()
# create an instance of PlayerPackage from a dict
player_package_from_dict = PlayerPackage.from_dict(player_package_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


