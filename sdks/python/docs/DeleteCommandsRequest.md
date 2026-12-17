# DeleteCommandsRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ids** | **List[int]** | The IDs of the commands that ran. | 

## Example

```python
from TebexPlugin.models.delete_commands_request import DeleteCommandsRequest

# TODO update the JSON string below
json = "{}"
# create an instance of DeleteCommandsRequest from a JSON string
delete_commands_request_instance = DeleteCommandsRequest.from_json(json)
# print the JSON string representation of the object
print(DeleteCommandsRequest.to_json())

# convert the object into a dict
delete_commands_request_dict = delete_commands_request_instance.to_dict()
# create an instance of DeleteCommandsRequest from a dict
delete_commands_request_from_dict = DeleteCommandsRequest.from_dict(delete_commands_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


