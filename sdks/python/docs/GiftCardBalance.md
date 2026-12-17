# GiftCardBalance


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**starting** | **str** |  | 
**remaining** | **str** |  | 
**currency** | **str** |  | 

## Example

```python
from TebexPlugin.models.gift_card_balance import GiftCardBalance

# TODO update the JSON string below
json = "{}"
# create an instance of GiftCardBalance from a JSON string
gift_card_balance_instance = GiftCardBalance.from_json(json)
# print the JSON string representation of the object
print(GiftCardBalance.to_json())

# convert the object into a dict
gift_card_balance_dict = gift_card_balance_instance.to_dict()
# create an instance of GiftCardBalance from a dict
gift_card_balance_from_dict = GiftCardBalance.from_dict(gift_card_balance_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


