# # ListingCategory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  |
**order** | **int** |  |
**name** | **string** |  |
**only_subcategories** | **bool** | True when the category only shows its subcategories. |
**subcategories** | [**\TebexPlugin\Model\ListingSubcategory[]**](ListingSubcategory.md) |  |
**packages** | [**\TebexPlugin\Model\ListingPackage[]**](ListingPackage.md) |  |
**gui_item** | **mixed** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
