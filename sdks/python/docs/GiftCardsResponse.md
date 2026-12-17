# GiftCardsResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**data** | [**List[GiftCard]**](GiftCard.md) |  | 
**meta** | [**GiftCardsResponseMeta**](GiftCardsResponseMeta.md) |  | [optional] 

## Example

```python
from TebexPlugin.models.gift_cards_response import GiftCardsResponse

# TODO update the JSON string below
json = "{}"
# create an instance of GiftCardsResponse from a JSON string
gift_cards_response_instance = GiftCardsResponse.from_json(json)
# print the JSON string representation of the object
print(GiftCardsResponse.to_json())

# convert the object into a dict
gift_cards_response_dict = gift_cards_response_instance.to_dict()
# create an instance of GiftCardsResponse from a dict
gift_cards_response_from_dict = GiftCardsResponse.from_dict(gift_cards_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


