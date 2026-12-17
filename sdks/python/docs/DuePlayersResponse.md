# DuePlayersResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**meta** | [**DuePlayersResponseMeta**](DuePlayersResponseMeta.md) |  | 
**players** | [**List[DuePlayer]**](DuePlayer.md) |  | 

## Example

```python
from TebexPlugin.models.due_players_response import DuePlayersResponse

# TODO update the JSON string below
json = "{}"
# create an instance of DuePlayersResponse from a JSON string
due_players_response_instance = DuePlayersResponse.from_json(json)
# print the JSON string representation of the object
print(DuePlayersResponse.to_json())

# convert the object into a dict
due_players_response_dict = due_players_response_instance.to_dict()
# create an instance of DuePlayersResponse from a dict
due_players_response_from_dict = DuePlayersResponse.from_dict(due_players_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


