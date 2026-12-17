# CreateBanRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**user** | **str** | The player&#39;s platform ID or username. | [optional] 
**ip** | **str** |  | [optional] 
**reason** | **str** |  | [optional] 

## Example

```python
from TebexPlugin.models.create_ban_request import CreateBanRequest

# TODO update the JSON string below
json = "{}"
# create an instance of CreateBanRequest from a JSON string
create_ban_request_instance = CreateBanRequest.from_json(json)
# print the JSON string representation of the object
print(CreateBanRequest.to_json())

# convert the object into a dict
create_ban_request_dict = create_ban_request_instance.to_dict()
# create an instance of CreateBanRequest from a dict
create_ban_request_from_dict = CreateBanRequest.from_dict(create_ban_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


