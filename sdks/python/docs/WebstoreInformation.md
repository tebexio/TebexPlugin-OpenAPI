# WebstoreInformation


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**account** | [**AccountInfo**](AccountInfo.md) |  | 
**server** | [**ServerInfo**](ServerInfo.md) |  | 
**analytics** | [**WebstoreInformationAnalytics**](WebstoreInformationAnalytics.md) |  | 

## Example

```python
from TebexPlugin.models.webstore_information import WebstoreInformation

# TODO update the JSON string below
json = "{}"
# create an instance of WebstoreInformation from a JSON string
webstore_information_instance = WebstoreInformation.from_json(json)
# print the JSON string representation of the object
print(WebstoreInformation.to_json())

# convert the object into a dict
webstore_information_dict = webstore_information_instance.to_dict()
# create an instance of WebstoreInformation from a dict
webstore_information_from_dict = WebstoreInformation.from_dict(webstore_information_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


