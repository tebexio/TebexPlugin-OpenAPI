

# Payment


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **Long** |  |  |
|**amount** | **String** | The amount paid, with two decimal places. |  |
|**date** | **String** | When the payment was made (ISO 8601). |  |
|**gateway** | [**PaymentGateway**](PaymentGateway.md) |  |  |
|**status** | **PaymentStatus** |  |  |
|**currency** | [**Currency**](Currency.md) |  |  |
|**email** | **String** |  |  |
|**player** | [**PaymentPlayer**](PaymentPlayer.md) |  |  |
|**packages** | [**List&lt;PaymentPackagesInner&gt;**](PaymentPackagesInner.md) |  |  |
|**notes** | [**List&lt;PaymentNotesInner&gt;**](PaymentNotesInner.md) |  |  |
|**creatorCode** | **String** |  |  |



