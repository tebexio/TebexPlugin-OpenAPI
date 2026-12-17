# CreateCouponRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **str** |  | 
**effective_on** | **str** | What the coupon applies to. &#x60;cart&#x60;, &#x60;package&#x60; and &#x60;category&#x60; are also accepted. | 
**packages** | **List[int]** | The package IDs, when &#x60;effective_on&#x60; is &#x60;packages&#x60;. | [optional] 
**categories** | **List[int]** | The category IDs, when &#x60;effective_on&#x60; is &#x60;categories&#x60;. | [optional] 
**discount_type** | **str** | &#x60;value&#x60; is also accepted for &#x60;amount&#x60;. | 
**discount_percentage** | **float** |  | [optional] 
**discount_amount** | **float** |  | [optional] 
**redeem_unlimited** | **str** | &#x60;\&quot;true\&quot;&#x60; for no usage limit; then &#x60;expire_limit&#x60; is ignored. | [optional] 
**expire_limit** | **int** | How many times the coupon can be used. Defaults to 1. | [optional] 
**expire_never** | **str** | &#x60;\&quot;true\&quot;&#x60; for a coupon that never expires; then &#x60;expire_date&#x60; is ignored. | [optional] 
**expire_date** | **str** | When the coupon expires, in UTC. Any date PHP can parse. | [optional] 
**start_date** | **str** | When the coupon starts, in UTC. Any date PHP can parse. | [optional] 
**basket_type** | **str** |  | [optional] [default to 'single']
**minimum** | **float** | The minimum basket value. Defaults to 1. | [optional] 
**redeem_limit** | **int** | How many times one player can use the coupon. 0 for no limit. | [optional] 
**discount_application_method** | **int** | How the discount is applied. Defaults to 0. | [optional] 
**note** | **str** |  | [optional] 
**username** | **str** | Restrict the coupon to one player (username or platform ID). | [optional] 

## Example

```python
from TebexPlugin.models.create_coupon_request import CreateCouponRequest

# TODO update the JSON string below
json = "{}"
# create an instance of CreateCouponRequest from a JSON string
create_coupon_request_instance = CreateCouponRequest.from_json(json)
# print the JSON string representation of the object
print(CreateCouponRequest.to_json())

# convert the object into a dict
create_coupon_request_dict = create_coupon_request_instance.to_dict()
# create an instance of CreateCouponRequest from a dict
create_coupon_request_from_dict = CreateCouponRequest.from_dict(create_coupon_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


