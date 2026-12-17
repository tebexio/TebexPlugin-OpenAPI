# PlayerLookup


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**player** | [**PlayerLookupPlayer**](PlayerLookupPlayer.md) |  | 
**ban_count** | **int** |  | 
**chargeback_rate** | **float** | The percentage of the player&#39;s payments that were charged back. | 
**payments** | [**List[PlayerLookupPaymentsInner]**](PlayerLookupPaymentsInner.md) |  | 
**purchase_totals** | **object** | The total spent on completed payments, keyed by currency code (an object such as &#x60;{\&quot;GBP\&quot;: 10}&#x60;). An empty array &#x60;[]&#x60; when the player has no completed payments. | 

## Example

```python
from TebexPlugin.models.player_lookup import PlayerLookup

# TODO update the JSON string below
json = "{}"
# create an instance of PlayerLookup from a JSON string
player_lookup_instance = PlayerLookup.from_json(json)
# print the JSON string representation of the object
print(PlayerLookup.to_json())

# convert the object into a dict
player_lookup_dict = player_lookup_instance.to_dict()
# create an instance of PlayerLookup from a dict
player_lookup_from_dict = PlayerLookup.from_dict(player_lookup_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


