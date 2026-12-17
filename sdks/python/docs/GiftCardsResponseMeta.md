# GiftCardsResponseMeta

Only present when `paginated=true`.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**pagination** | [**GiftCardsResponseMetaPagination**](GiftCardsResponseMetaPagination.md) |  | [optional] 

## Example

```python
from TebexPlugin.models.gift_cards_response_meta import GiftCardsResponseMeta

# TODO update the JSON string below
json = "{}"
# create an instance of GiftCardsResponseMeta from a JSON string
gift_cards_response_meta_instance = GiftCardsResponseMeta.from_json(json)
# print the JSON string representation of the object
print(GiftCardsResponseMeta.to_json())

# convert the object into a dict
gift_cards_response_meta_dict = gift_cards_response_meta_instance.to_dict()
# create an instance of GiftCardsResponseMeta from a dict
gift_cards_response_meta_from_dict = GiftCardsResponseMeta.from_dict(gift_cards_response_meta_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


