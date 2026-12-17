# GiftCardsResponseMetaPagination


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**total** | **int** |  | 
**count** | **int** |  | 
**per_page** | **int** |  | 
**current_page** | **int** |  | 
**total_pages** | **int** |  | 
**links** | **object** | &#x60;previous&#x60; and &#x60;next&#x60; page URLs when there are any (an object); an empty array &#x60;[]&#x60; otherwise. | 

## Example

```python
from TebexPlugin.models.gift_cards_response_meta_pagination import GiftCardsResponseMetaPagination

# TODO update the JSON string below
json = "{}"
# create an instance of GiftCardsResponseMetaPagination from a JSON string
gift_cards_response_meta_pagination_instance = GiftCardsResponseMetaPagination.from_json(json)
# print the JSON string representation of the object
print(GiftCardsResponseMetaPagination.to_json())

# convert the object into a dict
gift_cards_response_meta_pagination_dict = gift_cards_response_meta_pagination_instance.to_dict()
# create an instance of GiftCardsResponseMetaPagination from a dict
gift_cards_response_meta_pagination_from_dict = GiftCardsResponseMetaPagination.from_dict(gift_cards_response_meta_pagination_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


