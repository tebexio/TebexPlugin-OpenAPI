# OfflineCommandsResponseMeta


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**limited** | **bool** | True when more than 500 commands are waiting. | 

## Example

```python
from TebexPlugin.models.offline_commands_response_meta import OfflineCommandsResponseMeta

# TODO update the JSON string below
json = "{}"
# create an instance of OfflineCommandsResponseMeta from a JSON string
offline_commands_response_meta_instance = OfflineCommandsResponseMeta.from_json(json)
# print the JSON string representation of the object
print(OfflineCommandsResponseMeta.to_json())

# convert the object into a dict
offline_commands_response_meta_dict = offline_commands_response_meta_instance.to_dict()
# create an instance of OfflineCommandsResponseMeta from a dict
offline_commands_response_meta_from_dict = OfflineCommandsResponseMeta.from_dict(offline_commands_response_meta_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


