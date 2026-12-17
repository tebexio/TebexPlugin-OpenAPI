# Ban


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**time** | **str** | When the ban was created (ISO 8601). | 
**ip** | **str** |  | 
**reason** | **str** |  | 
**user** | [**BanUser**](BanUser.md) |  | [optional] 

## Example

```python
from TebexPlugin.models.ban import Ban

# TODO update the JSON string below
json = "{}"
# create an instance of Ban from a JSON string
ban_instance = Ban.from_json(json)
# print the JSON string representation of the object
print(Ban.to_json())

# convert the object into a dict
ban_dict = ban_instance.to_dict()
# create an instance of Ban from a dict
ban_from_dict = Ban.from_dict(ban_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


