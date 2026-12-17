# DuePlayer


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** | Tebex&#39;s internal player ID. Pass it to &#x60;GET /queue/online-commands/{playerId}&#x60;. | 
**name** | **str** |  | 
**uuid** | **str** | The player&#39;s platform ID. Null for offline-mode Minecraft stores. | 

## Example

```python
from TebexPlugin.models.due_player import DuePlayer

# TODO update the JSON string below
json = "{}"
# create an instance of DuePlayer from a JSON string
due_player_instance = DuePlayer.from_json(json)
# print the JSON string representation of the object
print(DuePlayer.to_json())

# convert the object into a dict
due_player_dict = due_player_instance.to_dict()
# create an instance of DuePlayer from a dict
due_player_from_dict = DuePlayer.from_dict(due_player_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


