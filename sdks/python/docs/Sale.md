# Sale


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**name** | **str** |  | 
**effective** | [**SaleEffective**](SaleEffective.md) |  | 
**discount** | [**SaleDiscount**](SaleDiscount.md) |  | 
**start** | **int** | Unix timestamp. | 
**expire** | **int** | Unix timestamp. | 
**order** | **int** |  | 

## Example

```python
from TebexPlugin.models.sale import Sale

# TODO update the JSON string below
json = "{}"
# create an instance of Sale from a JSON string
sale_instance = Sale.from_json(json)
# print the JSON string representation of the object
print(Sale.to_json())

# convert the object into a dict
sale_dict = sale_instance.to_dict()
# create an instance of Sale from a dict
sale_from_dict = Sale.from_dict(sale_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


