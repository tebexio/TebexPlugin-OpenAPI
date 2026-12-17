# OfflineCommandsResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**meta** | [**OfflineCommandsResponseMeta**](OfflineCommandsResponseMeta.md) |  | 
**commands** | [**List[OfflineCommand]**](OfflineCommand.md) |  | 

## Example

```python
from TebexPlugin.models.offline_commands_response import OfflineCommandsResponse

# TODO update the JSON string below
json = "{}"
# create an instance of OfflineCommandsResponse from a JSON string
offline_commands_response_instance = OfflineCommandsResponse.from_json(json)
# print the JSON string representation of the object
print(OfflineCommandsResponse.to_json())

# convert the object into a dict
offline_commands_response_dict = offline_commands_response_instance.to_dict()
# create an instance of OfflineCommandsResponse from a dict
offline_commands_response_from_dict = OfflineCommandsResponse.from_dict(offline_commands_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


