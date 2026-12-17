# PlayerLookupPlayer


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **str** | The player&#39;s platform ID. | 
**username** | **str** |  | 
**meta** | **str** | Platform data about the player, as a JSON-encoded string. | 
**plugin_username_id** | **int** | Tebex&#39;s internal player ID. | 

## Example

```python
from TebexPlugin.models.player_lookup_player import PlayerLookupPlayer

# TODO update the JSON string below
json = "{}"
# create an instance of PlayerLookupPlayer from a JSON string
player_lookup_player_instance = PlayerLookupPlayer.from_json(json)
# print the JSON string representation of the object
print(PlayerLookupPlayer.to_json())

# convert the object into a dict
player_lookup_player_dict = player_lookup_player_instance.to_dict()
# create an instance of PlayerLookupPlayer from a dict
player_lookup_player_from_dict = PlayerLookupPlayer.from_dict(player_lookup_player_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


