# CommandPlayer


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **str** | Tebex&#39;s internal player ID, as a string. | 
**name** | **str** |  | 
**uuid** | **str** | The player&#39;s platform ID; replaces &#x60;{id}&#x60; in commands. Null for offline-mode Minecraft stores. | 
**meta** | **Dict[str, object]** | Platform data about the player. Its keys depend on the game type. | 

## Example

```python
from TebexPlugin.models.command_player import CommandPlayer

# TODO update the JSON string below
json = "{}"
# create an instance of CommandPlayer from a JSON string
command_player_instance = CommandPlayer.from_json(json)
# print the JSON string representation of the object
print(CommandPlayer.to_json())

# convert the object into a dict
command_player_dict = command_player_instance.to_dict()
# create an instance of CommandPlayer from a dict
command_player_from_dict = CommandPlayer.from_dict(command_player_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


