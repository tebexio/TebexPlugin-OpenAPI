# ListingCategory


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**order** | **int** |  | 
**name** | **str** |  | 
**only_subcategories** | **bool** | True when the category only shows its subcategories. | 
**subcategories** | [**List[ListingSubcategory]**](ListingSubcategory.md) |  | 
**packages** | [**List[ListingPackage]**](ListingPackage.md) |  | 
**gui_item** | **object** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

## Example

```python
from TebexPlugin.models.listing_category import ListingCategory

# TODO update the JSON string below
json = "{}"
# create an instance of ListingCategory from a JSON string
listing_category_instance = ListingCategory.from_json(json)
# print the JSON string representation of the object
print(ListingCategory.to_json())

# convert the object into a dict
listing_category_dict = listing_category_instance.to_dict()
# create an instance of ListingCategory from a dict
listing_category_from_dict = ListingCategory.from_dict(listing_category_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


