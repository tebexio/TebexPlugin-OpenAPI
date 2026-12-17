# ListingPackageSale


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**active** | **bool** |  | 
**discount** | **float** | The total discount from active sales. | 

## Example

```python
from TebexPlugin.models.listing_package_sale import ListingPackageSale

# TODO update the JSON string below
json = "{}"
# create an instance of ListingPackageSale from a JSON string
listing_package_sale_instance = ListingPackageSale.from_json(json)
# print the JSON string representation of the object
print(ListingPackageSale.to_json())

# convert the object into a dict
listing_package_sale_dict = listing_package_sale_instance.to_dict()
# create an instance of ListingPackageSale from a dict
listing_package_sale_from_dict = ListingPackageSale.from_dict(listing_package_sale_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


