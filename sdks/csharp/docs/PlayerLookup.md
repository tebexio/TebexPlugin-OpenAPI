# TebexPlugin.Model.PlayerLookup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Player** | [**PlayerLookupPlayer**](PlayerLookupPlayer.md) |  | 
**BanCount** | **int** |  | 
**ChargebackRate** | **decimal** | The percentage of the player&#39;s payments that were charged back. | 
**Payments** | [**List&lt;PlayerLookupPaymentsInner&gt;**](PlayerLookupPaymentsInner.md) |  | 
**PurchaseTotals** | **Object** | The total spent on completed payments, keyed by currency code (an object such as &#x60;{\&quot;GBP\&quot;: 10}&#x60;). An empty array &#x60;[]&#x60; when the player has no completed payments. | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

