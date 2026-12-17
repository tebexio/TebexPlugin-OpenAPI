

# CommunityGoal


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **Long** |  |  |
|**createdAt** | **String** | &#x60;Y-m-d H:i:s&#x60;. |  |
|**updatedAt** | **String** | &#x60;Y-m-d H:i:s&#x60;. |  |
|**account** | **Long** | The webstore ID. |  |
|**name** | **String** |  |  |
|**description** | **String** |  |  |
|**image** | **String** | The image file name, or null. |  |
|**target** | **String** | The goal amount, as a decimal string. |  |
|**current** | **String** | The amount raised so far, as a decimal string. |  |
|**repeatable** | [**RepeatableEnum**](#RepeatableEnum) | 1 when the goal starts again once reached, otherwise 0. |  |
|**lastAchieved** | **String** | When the goal was last reached (&#x60;Y-m-d H:i:s&#x60;), or null. |  |
|**timesAchieved** | **Integer** |  |  |
|**status** | [**StatusEnum**](#StatusEnum) |  |  |
|**sale** | **Long** | The sale started when the goal is reached, or 0. |  |



## Enum: RepeatableEnum

| Name | Value |
|---- | -----|
| NUMBER_0 | 0 |
| NUMBER_1 | 1 |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| ACTIVE | &quot;active&quot; |
| COMPLETED | &quot;completed&quot; |
| DISABLED | &quot;disabled&quot; |



