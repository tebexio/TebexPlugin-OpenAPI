# CreateGiftCardRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**amount** | **float** |  | 
**note** | **str** |  | [optional] 
**expires_at** | **str** | When the gift card expires. Any date PHP can parse; dates in the past are ignored. | [optional] 

## Example

```python
from TebexPlugin.models.create_gift_card_request import CreateGiftCardRequest

# TODO update the JSON string below
json = "{}"
# create an instance of CreateGiftCardRequest from a JSON string
create_gift_card_request_instance = CreateGiftCardRequest.from_json(json)
# print the JSON string representation of the object
print(CreateGiftCardRequest.to_json())

# convert the object into a dict
create_gift_card_request_dict = create_gift_card_request_instance.to_dict()
# create an instance of CreateGiftCardRequest from a dict
create_gift_card_request_from_dict = CreateGiftCardRequest.from_dict(create_gift_card_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


