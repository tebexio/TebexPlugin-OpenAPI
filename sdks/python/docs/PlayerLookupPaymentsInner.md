# PlayerLookupPaymentsInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**txn_id** | **str** |  | 
**time** | **int** | Unix timestamp. | 
**price** | **float** |  | 
**currency** | **str** |  | 
**status** | **int** | The payment status ID (1 is Complete). | 

## Example

```python
from TebexPlugin.models.player_lookup_payments_inner import PlayerLookupPaymentsInner

# TODO update the JSON string below
json = "{}"
# create an instance of PlayerLookupPaymentsInner from a JSON string
player_lookup_payments_inner_instance = PlayerLookupPaymentsInner.from_json(json)
# print the JSON string representation of the object
print(PlayerLookupPaymentsInner.to_json())

# convert the object into a dict
player_lookup_payments_inner_dict = player_lookup_payments_inner_instance.to_dict()
# create an instance of PlayerLookupPaymentsInner from a dict
player_lookup_payments_inner_from_dict = PlayerLookupPaymentsInner.from_dict(player_lookup_payments_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


