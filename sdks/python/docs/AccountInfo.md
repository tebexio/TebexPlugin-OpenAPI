# AccountInfo


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**domain** | **str** | The webstore&#39;s URL. | 
**name** | **str** |  | 
**currency** | [**Currency**](Currency.md) |  | 
**online_mode** | **bool** | Whether the store checks usernames with the platform. | 
**game_type** | **str** | The store&#39;s game type. Offline and Geyser Minecraft stores return &#x60;Minecraft (Offline/Geyser)&#x60;. | 
**log_events** | **bool** | Always true. | 
**public_token** | **str** | The webstore&#39;s public token, as used by the Headless API. | 

## Example

```python
from TebexPlugin.models.account_info import AccountInfo

# TODO update the JSON string below
json = "{}"
# create an instance of AccountInfo from a JSON string
account_info_instance = AccountInfo.from_json(json)
# print the JSON string representation of the object
print(AccountInfo.to_json())

# convert the object into a dict
account_info_dict = account_info_instance.to_dict()
# create an instance of AccountInfo from a dict
account_info_from_dict = AccountInfo.from_dict(account_info_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


