# PluginVersion


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **str** |  | 
**released** | **str** | When the version was released, as &#x60;Y-m-d\\TH:i:sO&#x60; (for example &#x60;2024-01-27T12:00:00+0000&#x60;). | 

## Example

```python
from TebexPlugin.models.plugin_version import PluginVersion

# TODO update the JSON string below
json = "{}"
# create an instance of PluginVersion from a JSON string
plugin_version_instance = PluginVersion.from_json(json)
# print the JSON string representation of the object
print(PluginVersion.to_json())

# convert the object into a dict
plugin_version_dict = plugin_version_instance.to_dict()
# create an instance of PluginVersion from a dict
plugin_version_from_dict = PluginVersion.from_dict(plugin_version_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


