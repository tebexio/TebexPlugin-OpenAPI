# Payment
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | **Long** |  | [default to null] |
| **amount** | **String** | The amount paid, with two decimal places. | [default to null] |
| **date** | **String** | When the payment was made (ISO 8601). | [default to null] |
| **gateway** | [**Payment_gateway**](Payment_gateway.md) |  | [default to null] |
| **status** | [**PaymentStatus**](PaymentStatus.md) |  | [default to null] |
| **currency** | [**Currency**](Currency.md) |  | [default to null] |
| **email** | **String** |  | [default to null] |
| **player** | [**Payment_player**](Payment_player.md) |  | [default to null] |
| **packages** | [**List**](Payment_packages_inner.md) |  | [default to null] |
| **notes** | [**List**](Payment_notes_inner.md) |  | [default to null] |
| **creator\_code** | **String** |  | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

