# PaymentPlayer


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** | Tebex&#39;s internal player ID, or 0 when the payment has no player. | 
**name** | **str** |  | 
**uuid** | **str** | The player&#39;s platform ID. | 

## Example

```python
from TebexPlugin.models.payment_player import PaymentPlayer

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentPlayer from a JSON string
payment_player_instance = PaymentPlayer.from_json(json)
# print the JSON string representation of the object
print(PaymentPlayer.to_json())

# convert the object into a dict
payment_player_dict = payment_player_instance.to_dict()
# create an instance of PaymentPlayer from a dict
payment_player_from_dict = PaymentPlayer.from_dict(payment_player_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


