# TebexPluginApi.CommunityGoal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **Number** |  | 
**createdAt** | **String** | &#x60;Y-m-d H:i:s&#x60;. | 
**updatedAt** | **String** | &#x60;Y-m-d H:i:s&#x60;. | 
**account** | **Number** | The webstore ID. | 
**name** | **String** |  | 
**description** | **String** |  | 
**image** | **String** | The image file name, or null. | 
**target** | **String** | The goal amount, as a decimal string. | 
**current** | **String** | The amount raised so far, as a decimal string. | 
**repeatable** | **Number** | 1 when the goal starts again once reached, otherwise 0. | 
**lastAchieved** | **String** | When the goal was last reached (&#x60;Y-m-d H:i:s&#x60;), or null. | 
**timesAchieved** | **Number** |  | 
**status** | **String** |  | 
**sale** | **Number** | The sale started when the goal is reached, or 0. | 



## Enum: RepeatableEnum


* `0` (value: `0`)

* `1` (value: `1`)





## Enum: StatusEnum


* `active` (value: `"active"`)

* `completed` (value: `"completed"`)

* `disabled` (value: `"disabled"`)




