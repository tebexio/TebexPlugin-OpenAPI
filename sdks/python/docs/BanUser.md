# BanUser

Only present when the ban is for a player.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ign** | **str** |  | 
**uuid** | **str** |  | 

## Example

```python
from TebexPlugin.models.ban_user import BanUser

# TODO update the JSON string below
json = "{}"
# create an instance of BanUser from a JSON string
ban_user_instance = BanUser.from_json(json)
# print the JSON string representation of the object
print(BanUser.to_json())

# convert the object into a dict
ban_user_dict = ban_user_instance.to_dict()
# create an instance of BanUser from a dict
ban_user_from_dict = BanUser.from_dict(ban_user_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


