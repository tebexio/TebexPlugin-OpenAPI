# TopUpGiftCardRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**amount** | **float** |  | 

## Example

```python
from TebexPlugin.models.top_up_gift_card_request import TopUpGiftCardRequest

# TODO update the JSON string below
json = "{}"
# create an instance of TopUpGiftCardRequest from a JSON string
top_up_gift_card_request_instance = TopUpGiftCardRequest.from_json(json)
# print the JSON string representation of the object
print(TopUpGiftCardRequest.to_json())

# convert the object into a dict
top_up_gift_card_request_dict = top_up_gift_card_request_instance.to_dict()
# create an instance of TopUpGiftCardRequest from a dict
top_up_gift_card_request_from_dict = TopUpGiftCardRequest.from_dict(top_up_gift_card_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


