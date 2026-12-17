# ListingSubcategory


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**order** | **int** |  | 
**name** | **str** |  | 
**packages** | [**List[ListingPackage]**](ListingPackage.md) |  | 
**gui_item** | **object** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

## Example

```python
from TebexPlugin.models.listing_subcategory import ListingSubcategory

# TODO update the JSON string below
json = "{}"
# create an instance of ListingSubcategory from a JSON string
listing_subcategory_instance = ListingSubcategory.from_json(json)
# print the JSON string representation of the object
print(ListingSubcategory.to_json())

# convert the object into a dict
listing_subcategory_dict = listing_subcategory_instance.to_dict()
# create an instance of ListingSubcategory from a dict
listing_subcategory_from_dict = ListingSubcategory.from_dict(listing_subcategory_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


