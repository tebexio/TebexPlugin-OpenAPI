# DuePlayersResponseMeta


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**execute_offline** | **bool** | True when there are offline commands to fetch. | 
**next_check** | **int** | Seconds to wait before calling &#x60;GET /queue&#x60; again (120 on the free plan, otherwise 60). | 
**more** | **bool** | Always false. | 

## Example

```python
from TebexPlugin.models.due_players_response_meta import DuePlayersResponseMeta

# TODO update the JSON string below
json = "{}"
# create an instance of DuePlayersResponseMeta from a JSON string
due_players_response_meta_instance = DuePlayersResponseMeta.from_json(json)
# print the JSON string representation of the object
print(DuePlayersResponseMeta.to_json())

# convert the object into a dict
due_players_response_meta_dict = due_players_response_meta_instance.to_dict()
# create an instance of DuePlayersResponseMeta from a dict
due_players_response_meta_from_dict = DuePlayersResponseMeta.from_dict(due_players_response_meta_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


