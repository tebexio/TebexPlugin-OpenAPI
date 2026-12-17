# OnlineCommand


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**command** | **str** |  | 
**payment** | **int** |  | 
**package** | **int** |  | 
**conditions** | [**OnlineCommandConditions**](OnlineCommandConditions.md) |  | 

## Example

```python
from TebexPlugin.models.online_command import OnlineCommand

# TODO update the JSON string below
json = "{}"
# create an instance of OnlineCommand from a JSON string
online_command_instance = OnlineCommand.from_json(json)
# print the JSON string representation of the object
print(OnlineCommand.to_json())

# convert the object into a dict
online_command_dict = online_command_instance.to_dict()
# create an instance of OnlineCommand from a dict
online_command_from_dict = OnlineCommand.from_dict(online_command_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


