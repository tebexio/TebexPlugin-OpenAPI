# Payment


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**amount** | **str** | The amount paid, with two decimal places. | 
**var_date** | **str** | When the payment was made (ISO 8601). | 
**gateway** | [**PaymentGateway**](PaymentGateway.md) |  | 
**status** | [**PaymentStatus**](PaymentStatus.md) |  | 
**currency** | [**Currency**](Currency.md) |  | 
**email** | **str** |  | 
**player** | [**PaymentPlayer**](PaymentPlayer.md) |  | 
**packages** | [**List[PaymentPackagesInner]**](PaymentPackagesInner.md) |  | 
**notes** | [**List[PaymentNotesInner]**](PaymentNotesInner.md) |  | 
**creator_code** | **str** |  | 

## Example

```python
from TebexPlugin.models.payment import Payment

# TODO update the JSON string below
json = "{}"
# create an instance of Payment from a JSON string
payment_instance = Payment.from_json(json)
# print the JSON string representation of the object
print(Payment.to_json())

# convert the object into a dict
payment_dict = payment_instance.to_dict()
# create an instance of Payment from a dict
payment_from_dict = Payment.from_dict(payment_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


