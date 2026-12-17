# OfflineCommandConditions


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**delay** | **int** | Seconds to wait before running the command. | 

## Example

```python
from TebexPlugin.models.offline_command_conditions import OfflineCommandConditions

# TODO update the JSON string below
json = "{}"
# create an instance of OfflineCommandConditions from a JSON string
offline_command_conditions_instance = OfflineCommandConditions.from_json(json)
# print the JSON string representation of the object
print(OfflineCommandConditions.to_json())

# convert the object into a dict
offline_command_conditions_dict = offline_command_conditions_instance.to_dict()
# create an instance of OfflineCommandConditions from a dict
offline_command_conditions_from_dict = OfflineCommandConditions.from_dict(offline_command_conditions_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


