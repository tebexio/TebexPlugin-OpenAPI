# Event


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**username_id** | **str** | The player&#39;s platform ID. | 
**event_type** | **str** | The event type. Only &#x60;server.join&#x60; is stored. | 
**event_date** | **str** | When the event happened. Any date PHP can parse. | 
**ip** | **str** | The player&#39;s IP address. | [optional] 

## Example

```python
from TebexPlugin.models.event import Event

# TODO update the JSON string below
json = "{}"
# create an instance of Event from a JSON string
event_instance = Event.from_json(json)
# print the JSON string representation of the object
print(Event.to_json())

# convert the object into a dict
event_dict = event_instance.to_dict()
# create an instance of Event from a dict
event_from_dict = Event.from_dict(event_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


