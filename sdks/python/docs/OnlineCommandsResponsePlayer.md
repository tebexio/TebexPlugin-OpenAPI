# OnlineCommandsResponsePlayer


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **str** | The player&#39;s platform ID (not the internal ID used in the path). | 
**username** | **str** |  | 
**meta** | **Dict[str, object]** | Platform data about the player. Its keys depend on the game type. | 

## Example

```python
from TebexPlugin.models.online_commands_response_player import OnlineCommandsResponsePlayer

# TODO update the JSON string below
json = "{}"
# create an instance of OnlineCommandsResponsePlayer from a JSON string
online_commands_response_player_instance = OnlineCommandsResponsePlayer.from_json(json)
# print the JSON string representation of the object
print(OnlineCommandsResponsePlayer.to_json())

# convert the object into a dict
online_commands_response_player_dict = online_commands_response_player_instance.to_dict()
# create an instance of OnlineCommandsResponsePlayer from a dict
online_commands_response_player_from_dict = OnlineCommandsResponsePlayer.from_dict(online_commands_response_player_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


