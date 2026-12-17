# SaleEffective


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**type** | **str** |  | 
**packages** | **List[int]** |  | 
**categories** | **List[int]** |  | 

## Example

```python
from TebexPlugin.models.sale_effective import SaleEffective

# TODO update the JSON string below
json = "{}"
# create an instance of SaleEffective from a JSON string
sale_effective_instance = SaleEffective.from_json(json)
# print the JSON string representation of the object
print(SaleEffective.to_json())

# convert the object into a dict
sale_effective_dict = sale_effective_instance.to_dict()
# create an instance of SaleEffective from a dict
sale_effective_from_dict = SaleEffective.from_dict(sale_effective_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


