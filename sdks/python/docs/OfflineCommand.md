# OfflineCommand


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**command** | **str** |  | 
**payment** | **int** | The payment ID, or null when the command was not created by a payment. | 
**package** | **int** | The package ID, or null when the command was not created by a package. | 
**conditions** | [**OfflineCommandConditions**](OfflineCommandConditions.md) |  | 
**player** | [**CommandPlayer**](CommandPlayer.md) |  | 

## Example

```python
from TebexPlugin.models.offline_command import OfflineCommand

# TODO update the JSON string below
json = "{}"
# create an instance of OfflineCommand from a JSON string
offline_command_instance = OfflineCommand.from_json(json)
# print the JSON string representation of the object
print(OfflineCommand.to_json())

# convert the object into a dict
offline_command_dict = offline_command_instance.to_dict()
# create an instance of OfflineCommand from a dict
offline_command_from_dict = OfflineCommand.from_dict(offline_command_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


