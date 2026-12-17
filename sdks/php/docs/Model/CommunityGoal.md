# # CommunityGoal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  |
**created_at** | **string** | &#x60;Y-m-d H:i:s&#x60;. |
**updated_at** | **string** | &#x60;Y-m-d H:i:s&#x60;. |
**account** | **int** | The webstore ID. |
**name** | **string** |  |
**description** | **string** |  |
**image** | **string** | The image file name, or null. |
**target** | **string** | The goal amount, as a decimal string. |
**current** | **string** | The amount raised so far, as a decimal string. |
**repeatable** | **int** | 1 when the goal starts again once reached, otherwise 0. |
**last_achieved** | **string** | When the goal was last reached (&#x60;Y-m-d H:i:s&#x60;), or null. |
**times_achieved** | **int** |  |
**status** | **string** |  |
**sale** | **int** | The sale started when the goal is reached, or 0. |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
