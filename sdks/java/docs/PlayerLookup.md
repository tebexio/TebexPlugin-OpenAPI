

# PlayerLookup


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**player** | [**PlayerLookupPlayer**](PlayerLookupPlayer.md) |  |  |
|**banCount** | **Integer** |  |  |
|**chargebackRate** | **BigDecimal** | The percentage of the player&#39;s payments that were charged back. |  |
|**payments** | [**List&lt;PlayerLookupPaymentsInner&gt;**](PlayerLookupPaymentsInner.md) |  |  |
|**purchaseTotals** | **Object** | The total spent on completed payments, keyed by currency code (an object such as &#x60;{\&quot;GBP\&quot;: 10}&#x60;). An empty array &#x60;[]&#x60; when the player has no completed payments. |  |



