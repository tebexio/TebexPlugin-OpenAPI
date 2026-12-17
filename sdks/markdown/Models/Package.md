# Package
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | **Long** |  | [default to null] |
| **name** | **String** |  | [default to null] |
| **image** | [**oas_any_type_not_mapped**](.md) | The image URL (a string), or &#x60;false&#x60; when there is no image. | [default to null] |
| **price** | **BigDecimal** |  | [default to null] |
| **expiry\_length** | **Integer** | How long the package lasts, in &#x60;expiry_period&#x60; units. 0 when it does not expire. | [default to null] |
| **expiry\_period** | **String** |  | [default to null] |
| **type** | **String** |  | [default to null] |
| **category** | [**Package_category**](Package_category.md) |  | [default to null] |
| **global\_limit** | **Integer** | How many times the package can be bought by anyone per &#x60;global_limit_period&#x60;. 0 for no limit. | [default to null] |
| **global\_limit\_period** | [**LimitPeriod**](LimitPeriod.md) |  | [default to null] |
| **user\_limit** | **Integer** | How many times one player can buy the package per &#x60;user_limit_period&#x60;. 0 for no limit. | [default to null] |
| **user\_limit\_period** | [**LimitPeriod**](LimitPeriod.md) |  | [default to null] |
| **servers** | [**List**](ServerInfo.md) | The game servers the package&#39;s commands run on. | [default to null] |
| **required\_packages** | **List** | Packages the player must own before buying this one. | [default to null] |
| **require\_any** | **Boolean** | True when owning any one of &#x60;required_packages&#x60; is enough. | [default to null] |
| **create\_giftcard** | [**oas_any_type_not_mapped**](.md) | The value of the gift card the package creates (a number), or &#x60;false&#x60; when it creates none. | [default to null] |
| **show\_until** | **String** | When the package is removed from the store, or null. | [default to null] |
| **gui\_item** | **String** |  | [default to null] |
| **disabled** | **Boolean** |  | [default to null] |
| **disable\_quantity** | **Boolean** |  | [default to null] |
| **custom\_price** | **Boolean** |  | [default to null] |
| **choose\_server** | **Boolean** |  | [default to null] |
| **limit\_expires** | **Boolean** |  | [default to null] |
| **inherit\_commands** | **Boolean** |  | [default to null] |
| **variable\_giftcard** | **Boolean** |  | [default to null] |
| **description** | **String** | The package description. Only present when &#x60;verbose&#x60; is set on &#x60;GET /packages&#x60;. | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

