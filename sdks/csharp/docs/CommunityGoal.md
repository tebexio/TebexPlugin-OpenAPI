# TebexPlugin.Model.CommunityGoal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **long** |  | 
**CreatedAt** | **string** | &#x60;Y-m-d H:i:s&#x60;. | 
**UpdatedAt** | **string** | &#x60;Y-m-d H:i:s&#x60;. | 
**Account** | **long** | The webstore ID. | 
**Name** | **string** |  | 
**Description** | **string** |  | 
**Image** | **string** | The image file name, or null. | 
**Target** | **string** | The goal amount, as a decimal string. | 
**Current** | **string** | The amount raised so far, as a decimal string. | 
**Repeatable** | **int** | 1 when the goal starts again once reached, otherwise 0. | 
**LastAchieved** | **string** | When the goal was last reached (&#x60;Y-m-d H:i:s&#x60;), or null. | 
**TimesAchieved** | **int** |  | 
**Status** | **string** |  | 
**Sale** | **long** | The sale started when the goal is reached, or 0. | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

