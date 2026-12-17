# OnlineCommandsResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**player** | [**OnlineCommandsResponsePlayer**](OnlineCommandsResponsePlayer.md) |  | 
**commands** | [**List[OnlineCommand]**](OnlineCommand.md) |  | 

## Example

```python
from TebexPlugin.models.online_commands_response import OnlineCommandsResponse

# TODO update the JSON string below
json = "{}"
# create an instance of OnlineCommandsResponse from a JSON string
online_commands_response_instance = OnlineCommandsResponse.from_json(json)
# print the JSON string representation of the object
print(OnlineCommandsResponse.to_json())

# convert the object into a dict
online_commands_response_dict = online_commands_response_instance.to_dict()
# create an instance of OnlineCommandsResponse from a dict
online_commands_response_from_dict = OnlineCommandsResponse.from_dict(online_commands_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


