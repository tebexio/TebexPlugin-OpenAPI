# # Payment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  |
**amount** | **string** | The amount paid, with two decimal places. |
**date** | **string** | When the payment was made (ISO 8601). |
**gateway** | [**\TebexPlugin\Model\PaymentGateway**](PaymentGateway.md) |  |
**status** | [**\TebexPlugin\Model\PaymentStatus**](PaymentStatus.md) |  |
**currency** | [**\TebexPlugin\Model\Currency**](Currency.md) |  |
**email** | **string** |  |
**player** | [**\TebexPlugin\Model\PaymentPlayer**](PaymentPlayer.md) |  |
**packages** | [**\TebexPlugin\Model\PaymentPackagesInner[]**](PaymentPackagesInner.md) |  |
**notes** | [**\TebexPlugin\Model\PaymentNotesInner[]**](PaymentNotesInner.md) |  |
**creator_code** | **string** |  |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
