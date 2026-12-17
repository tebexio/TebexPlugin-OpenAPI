# PlayerLookup
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **player** | [**PlayerLookup_player**](PlayerLookup_player.md) |  | [default to null] |
| **banCount** | **Integer** |  | [default to null] |
| **chargebackRate** | **BigDecimal** | The percentage of the player&#39;s payments that were charged back. | [default to null] |
| **payments** | [**List**](PlayerLookup_payments_inner.md) |  | [default to null] |
| **purchaseTotals** | [**oas_any_type_not_mapped**](.md) | The total spent on completed payments, keyed by currency code (an object such as &#x60;{\&quot;GBP\&quot;: 10}&#x60;). An empty array &#x60;[]&#x60; when the player has no completed payments. | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

