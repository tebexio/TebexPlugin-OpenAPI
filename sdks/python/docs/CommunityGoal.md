# CommunityGoal


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**created_at** | **str** | &#x60;Y-m-d H:i:s&#x60;. | 
**updated_at** | **str** | &#x60;Y-m-d H:i:s&#x60;. | 
**account** | **int** | The webstore ID. | 
**name** | **str** |  | 
**description** | **str** |  | 
**image** | **str** | The image file name, or null. | 
**target** | **str** | The goal amount, as a decimal string. | 
**current** | **str** | The amount raised so far, as a decimal string. | 
**repeatable** | **int** | 1 when the goal starts again once reached, otherwise 0. | 
**last_achieved** | **str** | When the goal was last reached (&#x60;Y-m-d H:i:s&#x60;), or null. | 
**times_achieved** | **int** |  | 
**status** | **str** |  | 
**sale** | **int** | The sale started when the goal is reached, or 0. | 

## Example

```python
from TebexPlugin.models.community_goal import CommunityGoal

# TODO update the JSON string below
json = "{}"
# create an instance of CommunityGoal from a JSON string
community_goal_instance = CommunityGoal.from_json(json)
# print the JSON string representation of the object
print(CommunityGoal.to_json())

# convert the object into a dict
community_goal_dict = community_goal_instance.to_dict()
# create an instance of CommunityGoal from a dict
community_goal_from_dict = CommunityGoal.from_dict(community_goal_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


