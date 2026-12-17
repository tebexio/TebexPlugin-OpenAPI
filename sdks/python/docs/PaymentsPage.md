# PaymentsPage

A page of payments. `total`, `last_page` and `last_page_url` are left out when `simple=true`.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**current_page** | **int** |  | 
**data** | [**List[Payment]**](Payment.md) |  | 
**first_page_url** | **str** |  | 
**var_from** | **int** |  | 
**last_page** | **int** |  | [optional] 
**last_page_url** | **str** |  | [optional] 
**next_page_url** | **str** |  | 
**path** | **str** |  | 
**per_page** | **int** |  | 
**prev_page_url** | **str** |  | 
**to** | **int** |  | 
**total** | **int** |  | [optional] 

## Example

```python
from TebexPlugin.models.payments_page import PaymentsPage

# TODO update the JSON string below
json = "{}"
# create an instance of PaymentsPage from a JSON string
payments_page_instance = PaymentsPage.from_json(json)
# print the JSON string representation of the object
print(PaymentsPage.to_json())

# convert the object into a dict
payments_page_dict = payments_page_instance.to_dict()
# create an instance of PaymentsPage from a dict
payments_page_from_dict = PaymentsPage.from_dict(payments_page_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


