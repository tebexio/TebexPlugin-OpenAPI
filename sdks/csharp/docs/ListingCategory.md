# TebexPlugin.Model.ListingCategory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **long** |  | 
**Order** | **int** |  | 
**Name** | **string** |  | 
**OnlySubcategories** | **bool** | True when the category only shows its subcategories. | 
**Subcategories** | [**List&lt;ListingSubcategory&gt;**](ListingSubcategory.md) |  | 
**Packages** | [**List&lt;ListingPackage&gt;**](ListingPackage.md) |  | 
**GuiItem** | **Object** | The item shown for this entry in an in-game GUI. A string set by the seller, or the integer default (&#x60;54&#x60; for categories, &#x60;339&#x60; for packages) when none is set. | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

