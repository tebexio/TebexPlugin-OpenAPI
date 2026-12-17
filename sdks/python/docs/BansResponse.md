# BansResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**data** | [**List[Ban]**](Ban.md) |  | 

## Example

```python
from TebexPlugin.models.bans_response import BansResponse

# TODO update the JSON string below
json = "{}"
# create an instance of BansResponse from a JSON string
bans_response_instance = BansResponse.from_json(json)
# print the JSON string representation of the object
print(BansResponse.to_json())

# convert the object into a dict
bans_response_dict = bans_response_instance.to_dict()
# create an instance of BansResponse from a dict
bans_response_from_dict = BansResponse.from_dict(bans_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


