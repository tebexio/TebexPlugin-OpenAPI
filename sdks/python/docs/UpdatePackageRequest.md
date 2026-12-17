# UpdatePackageRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **str** |  | [optional] 
**price** | **float** |  | [optional] 
**disabled** | **bool** |  | [optional] 

## Example

```python
from TebexPlugin.models.update_package_request import UpdatePackageRequest

# TODO update the JSON string below
json = "{}"
# create an instance of UpdatePackageRequest from a JSON string
update_package_request_instance = UpdatePackageRequest.from_json(json)
# print the JSON string representation of the object
print(UpdatePackageRequest.to_json())

# convert the object into a dict
update_package_request_dict = update_package_request_instance.to_dict()
# create an instance of UpdatePackageRequest from a dict
update_package_request_from_dict = UpdatePackageRequest.from_dict(update_package_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


