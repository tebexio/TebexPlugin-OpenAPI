# # PlayerLookup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**player** | [**\TebexPlugin\Model\PlayerLookupPlayer**](PlayerLookupPlayer.md) |  |
**ban_count** | **int** |  |
**chargeback_rate** | **float** | The percentage of the player&#39;s payments that were charged back. |
**payments** | [**\TebexPlugin\Model\PlayerLookupPaymentsInner[]**](PlayerLookupPaymentsInner.md) |  |
**purchase_totals** | **mixed** | The total spent on completed payments, keyed by currency code (an object such as &#x60;{\&quot;GBP\&quot;: 10}&#x60;). An empty array &#x60;[]&#x60; when the player has no completed payments. |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
