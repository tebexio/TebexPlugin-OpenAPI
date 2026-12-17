# OnlineCommandConditions


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**delay** | **int** | Seconds to wait before running the command. | 
**slots** | **int** | Free inventory slots the player needs before the command runs. | 

## Example

```python
from TebexPlugin.models.online_command_conditions import OnlineCommandConditions

# TODO update the JSON string below
json = "{}"
# create an instance of OnlineCommandConditions from a JSON string
online_command_conditions_instance = OnlineCommandConditions.from_json(json)
# print the JSON string representation of the object
print(OnlineCommandConditions.to_json())

# convert the object into a dict
online_command_conditions_dict = online_command_conditions_instance.to_dict()
# create an instance of OnlineCommandConditions from a dict
online_command_conditions_from_dict = OnlineCommandConditions.from_dict(online_command_conditions_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


