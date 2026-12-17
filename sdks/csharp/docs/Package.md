# TebexPlugin.Model.Package

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **long** |  | 
**Name** | **string** |  | 
**Image** | **Object** | The image URL (a string), or &#x60;false&#x60; when there is no image. | 
**Price** | **decimal** |  | 
**ExpiryLength** | **int** | How long the package lasts, in &#x60;expiry_period&#x60; units. 0 when it does not expire. | 
**ExpiryPeriod** | **string** |  | 
**Type** | **string** |  | 
**Category** | [**PackageCategory**](PackageCategory.md) |  | 
**GlobalLimit** | **int** | How many times the package can be bought by anyone per &#x60;global_limit_period&#x60;. 0 for no limit. | 
**GlobalLimitPeriod** | **LimitPeriod** |  | 
**UserLimit** | **int** | How many times one player can buy the package per &#x60;user_limit_period&#x60;. 0 for no limit. | 
**UserLimitPeriod** | **LimitPeriod** |  | 
**Servers** | [**List&lt;ServerInfo&gt;**](ServerInfo.md) | The game servers the package&#39;s commands run on. | 
**RequiredPackages** | **List&lt;long&gt;** | Packages the player must own before buying this one. | 
**RequireAny** | **bool** | True when owning any one of &#x60;required_packages&#x60; is enough. | 
**CreateGiftcard** | **Object** | The value of the gift card the package creates (a number), or &#x60;false&#x60; when it creates none. | 
**ShowUntil** | **string** | When the package is removed from the store, or null. | 
**GuiItem** | **string** |  | 
**Disabled** | **bool** |  | 
**DisableQuantity** | **bool** |  | 
**CustomPrice** | **bool** |  | 
**ChooseServer** | **bool** |  | 
**LimitExpires** | **bool** |  | 
**InheritCommands** | **bool** |  | 
**VariableGiftcard** | **bool** |  | 
**Description** | **string** | The package description. Only present when &#x60;verbose&#x60; is set on &#x60;GET /packages&#x60;. | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

