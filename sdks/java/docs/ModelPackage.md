

# ModelPackage


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **Long** |  |  |
|**name** | **String** |  |  |
|**image** | **Object** | The image URL (a string), or &#x60;false&#x60; when there is no image. |  |
|**price** | **BigDecimal** |  |  |
|**expiryLength** | **Integer** | How long the package lasts, in &#x60;expiry_period&#x60; units. 0 when it does not expire. |  |
|**expiryPeriod** | [**ExpiryPeriodEnum**](#ExpiryPeriodEnum) |  |  |
|**type** | [**TypeEnum**](#TypeEnum) |  |  |
|**category** | [**PackageCategory**](PackageCategory.md) |  |  |
|**globalLimit** | **Integer** | How many times the package can be bought by anyone per &#x60;global_limit_period&#x60;. 0 for no limit. |  |
|**globalLimitPeriod** | **LimitPeriod** |  |  |
|**userLimit** | **Integer** | How many times one player can buy the package per &#x60;user_limit_period&#x60;. 0 for no limit. |  |
|**userLimitPeriod** | **LimitPeriod** |  |  |
|**servers** | [**List&lt;ServerInfo&gt;**](ServerInfo.md) | The game servers the package&#39;s commands run on. |  |
|**requiredPackages** | **List&lt;Long&gt;** | Packages the player must own before buying this one. |  |
|**requireAny** | **Boolean** | True when owning any one of &#x60;required_packages&#x60; is enough. |  |
|**createGiftcard** | **Object** | The value of the gift card the package creates (a number), or &#x60;false&#x60; when it creates none. |  |
|**showUntil** | **String** | When the package is removed from the store, or null. |  |
|**guiItem** | **String** |  |  |
|**disabled** | **Boolean** |  |  |
|**disableQuantity** | **Boolean** |  |  |
|**customPrice** | **Boolean** |  |  |
|**chooseServer** | **Boolean** |  |  |
|**limitExpires** | **Boolean** |  |  |
|**inheritCommands** | **Boolean** |  |  |
|**variableGiftcard** | **Boolean** |  |  |
|**description** | **String** | The package description. Only present when &#x60;verbose&#x60; is set on &#x60;GET /packages&#x60;. |  [optional] |



## Enum: ExpiryPeriodEnum

| Name | Value |
|---- | -----|
| MINUTE | &quot;minute&quot; |
| HOUR | &quot;hour&quot; |
| DAY | &quot;day&quot; |
| WEEK | &quot;week&quot; |
| MONTH | &quot;month&quot; |
| YEAR | &quot;year&quot; |



## Enum: TypeEnum

| Name | Value |
|---- | -----|
| SINGLE | &quot;single&quot; |
| SUBSCRIPTION | &quot;subscription&quot; |
| BOTH | &quot;both&quot; |



