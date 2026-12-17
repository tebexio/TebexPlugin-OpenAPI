# ListingPackage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**order** | **int** |  | 
**name** | **str** |  | 
**price** | **str** | The full price before any sale, with two decimal places. | 
**sale** | [**ListingPackageSale**](ListingPackageSale.md) |  | 
**image** | **object** | The image URL (a string), or &#x60;false&#x60; when there is no image. | 
**gui_item** | **object** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

## Example

```python
from TebexPlugin.models.listing_package import ListingPackage

# TODO update the JSON string below
json = "{}"
# create an instance of ListingPackage from a JSON string
listing_package_instance = ListingPackage.from_json(json)
# print the JSON string representation of the object
print(ListingPackage.to_json())

# convert the object into a dict
listing_package_dict = listing_package_instance.to_dict()
# create an instance of ListingPackage from a dict
listing_package_from_dict = ListingPackage.from_dict(listing_package_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


