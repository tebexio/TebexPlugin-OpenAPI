import localVarRequest from 'request';

export * from './accountInfo';
export * from './ban';
export * from './banResponse';
export * from './banUser';
export * from './bansResponse';
export * from './checkoutRequest';
export * from './checkoutUrl';
export * from './commandPlayer';
export * from './communityGoal';
export * from './coupon';
export * from './couponDiscount';
export * from './couponEffective';
export * from './couponExpire';
export * from './couponResponse';
export * from './couponsPage';
export * from './createBanRequest';
export * from './createCouponRequest';
export * from './createGiftCardRequest';
export * from './createPaymentRequest';
export * from './createPaymentRequestPackagesInner';
export * from './currency';
export * from './deleteCommandsRequest';
export * from './duePlayer';
export * from './duePlayersResponse';
export * from './duePlayersResponseMeta';
export * from './event';
export * from './giftCard';
export * from './giftCardBalance';
export * from './giftCardResponse';
export * from './giftCardsResponse';
export * from './giftCardsResponseMeta';
export * from './giftCardsResponseMetaPagination';
export * from './limitPeriod';
export * from './listingCategory';
export * from './listingPackage';
export * from './listingPackageSale';
export * from './listingResponse';
export * from './listingSubcategory';
export * from './modelError';
export * from './offlineCommand';
export * from './offlineCommandConditions';
export * from './offlineCommandsResponse';
export * from './offlineCommandsResponseMeta';
export * from './onlineCommand';
export * from './onlineCommandConditions';
export * from './onlineCommandsResponse';
export * from './onlineCommandsResponsePlayer';
export * from './package';
export * from './packageCategory';
export * from './pagination';
export * from './payment';
export * from './paymentField';
export * from './paymentFieldUsernameValidation';
export * from './paymentGateway';
export * from './paymentNoteRequest';
export * from './paymentNotesInner';
export * from './paymentPackagesInner';
export * from './paymentPlayer';
export * from './paymentStatus';
export * from './paymentsPage';
export * from './playerLookup';
export * from './playerLookupPaymentsInner';
export * from './playerLookupPlayer';
export * from './playerPackage';
export * from './playerPackagePackage';
export * from './pluginVersion';
export * from './sale';
export * from './saleDiscount';
export * from './saleEffective';
export * from './salesResponse';
export * from './serverInfo';
export * from './topUpGiftCardRequest';
export * from './updatePackageRequest';
export * from './updatePaymentRequest';
export * from './webstoreInformation';
export * from './webstoreInformationAnalytics';
export * from './webstoreInformationAnalyticsInternal';

import * as fs from 'fs';

export interface RequestDetailedFile {
    value: Buffer;
    options?: {
        filename?: string;
        contentType?: string;
    }
}

export type RequestFile = string | Buffer | fs.ReadStream | RequestDetailedFile;


import { AccountInfo } from './accountInfo';
import { Ban } from './ban';
import { BanResponse } from './banResponse';
import { BanUser } from './banUser';
import { BansResponse } from './bansResponse';
import { CheckoutRequest } from './checkoutRequest';
import { CheckoutUrl } from './checkoutUrl';
import { CommandPlayer } from './commandPlayer';
import { CommunityGoal } from './communityGoal';
import { Coupon } from './coupon';
import { CouponDiscount } from './couponDiscount';
import { CouponEffective } from './couponEffective';
import { CouponExpire } from './couponExpire';
import { CouponResponse } from './couponResponse';
import { CouponsPage } from './couponsPage';
import { CreateBanRequest } from './createBanRequest';
import { CreateCouponRequest } from './createCouponRequest';
import { CreateGiftCardRequest } from './createGiftCardRequest';
import { CreatePaymentRequest } from './createPaymentRequest';
import { CreatePaymentRequestPackagesInner } from './createPaymentRequestPackagesInner';
import { Currency } from './currency';
import { DeleteCommandsRequest } from './deleteCommandsRequest';
import { DuePlayer } from './duePlayer';
import { DuePlayersResponse } from './duePlayersResponse';
import { DuePlayersResponseMeta } from './duePlayersResponseMeta';
import { Event } from './event';
import { GiftCard } from './giftCard';
import { GiftCardBalance } from './giftCardBalance';
import { GiftCardResponse } from './giftCardResponse';
import { GiftCardsResponse } from './giftCardsResponse';
import { GiftCardsResponseMeta } from './giftCardsResponseMeta';
import { GiftCardsResponseMetaPagination } from './giftCardsResponseMetaPagination';
import { LimitPeriod } from './limitPeriod';
import { ListingCategory } from './listingCategory';
import { ListingPackage } from './listingPackage';
import { ListingPackageSale } from './listingPackageSale';
import { ListingResponse } from './listingResponse';
import { ListingSubcategory } from './listingSubcategory';
import { ModelError } from './modelError';
import { OfflineCommand } from './offlineCommand';
import { OfflineCommandConditions } from './offlineCommandConditions';
import { OfflineCommandsResponse } from './offlineCommandsResponse';
import { OfflineCommandsResponseMeta } from './offlineCommandsResponseMeta';
import { OnlineCommand } from './onlineCommand';
import { OnlineCommandConditions } from './onlineCommandConditions';
import { OnlineCommandsResponse } from './onlineCommandsResponse';
import { OnlineCommandsResponsePlayer } from './onlineCommandsResponsePlayer';
import { Package } from './package';
import { PackageCategory } from './packageCategory';
import { Pagination } from './pagination';
import { Payment } from './payment';
import { PaymentField } from './paymentField';
import { PaymentFieldUsernameValidation } from './paymentFieldUsernameValidation';
import { PaymentGateway } from './paymentGateway';
import { PaymentNoteRequest } from './paymentNoteRequest';
import { PaymentNotesInner } from './paymentNotesInner';
import { PaymentPackagesInner } from './paymentPackagesInner';
import { PaymentPlayer } from './paymentPlayer';
import { PaymentStatus } from './paymentStatus';
import { PaymentsPage } from './paymentsPage';
import { PlayerLookup } from './playerLookup';
import { PlayerLookupPaymentsInner } from './playerLookupPaymentsInner';
import { PlayerLookupPlayer } from './playerLookupPlayer';
import { PlayerPackage } from './playerPackage';
import { PlayerPackagePackage } from './playerPackagePackage';
import { PluginVersion } from './pluginVersion';
import { Sale } from './sale';
import { SaleDiscount } from './saleDiscount';
import { SaleEffective } from './saleEffective';
import { SalesResponse } from './salesResponse';
import { ServerInfo } from './serverInfo';
import { TopUpGiftCardRequest } from './topUpGiftCardRequest';
import { UpdatePackageRequest } from './updatePackageRequest';
import { UpdatePaymentRequest } from './updatePaymentRequest';
import { WebstoreInformation } from './webstoreInformation';
import { WebstoreInformationAnalytics } from './webstoreInformationAnalytics';
import { WebstoreInformationAnalyticsInternal } from './webstoreInformationAnalyticsInternal';

/* tslint:disable:no-unused-variable */
let primitives = [
                    "string",
                    "boolean",
                    "double",
                    "integer",
                    "long",
                    "float",
                    "number",
                    "any"
                 ];

let enumsMap: {[index: string]: any} = {
        "CommunityGoal.RepeatableEnum": CommunityGoal.RepeatableEnum,
        "CommunityGoal.StatusEnum": CommunityGoal.StatusEnum,
        "Coupon.BasketTypeEnum": Coupon.BasketTypeEnum,
        "CouponDiscount.TypeEnum": CouponDiscount.TypeEnum,
        "CouponEffective.TypeEnum": CouponEffective.TypeEnum,
        "CouponExpire.RedeemUnlimitedEnum": CouponExpire.RedeemUnlimitedEnum,
        "CouponExpire.ExpireNeverEnum": CouponExpire.ExpireNeverEnum,
        "CreateCouponRequest.EffectiveOnEnum": CreateCouponRequest.EffectiveOnEnum,
        "CreateCouponRequest.DiscountTypeEnum": CreateCouponRequest.DiscountTypeEnum,
        "CreateCouponRequest.RedeemUnlimitedEnum": CreateCouponRequest.RedeemUnlimitedEnum,
        "CreateCouponRequest.ExpireNeverEnum": CreateCouponRequest.ExpireNeverEnum,
        "CreateCouponRequest.BasketTypeEnum": CreateCouponRequest.BasketTypeEnum,
        "LimitPeriod": LimitPeriod,
        "Package.ExpiryPeriodEnum": Package.ExpiryPeriodEnum,
        "Package.TypeEnum": Package.TypeEnum,
        "PaymentStatus": PaymentStatus,
        "SaleDiscount.TypeEnum": SaleDiscount.TypeEnum,
        "SaleEffective.TypeEnum": SaleEffective.TypeEnum,
}

let typeMap: {[index: string]: any} = {
    "AccountInfo": AccountInfo,
    "Ban": Ban,
    "BanResponse": BanResponse,
    "BanUser": BanUser,
    "BansResponse": BansResponse,
    "CheckoutRequest": CheckoutRequest,
    "CheckoutUrl": CheckoutUrl,
    "CommandPlayer": CommandPlayer,
    "CommunityGoal": CommunityGoal,
    "Coupon": Coupon,
    "CouponDiscount": CouponDiscount,
    "CouponEffective": CouponEffective,
    "CouponExpire": CouponExpire,
    "CouponResponse": CouponResponse,
    "CouponsPage": CouponsPage,
    "CreateBanRequest": CreateBanRequest,
    "CreateCouponRequest": CreateCouponRequest,
    "CreateGiftCardRequest": CreateGiftCardRequest,
    "CreatePaymentRequest": CreatePaymentRequest,
    "CreatePaymentRequestPackagesInner": CreatePaymentRequestPackagesInner,
    "Currency": Currency,
    "DeleteCommandsRequest": DeleteCommandsRequest,
    "DuePlayer": DuePlayer,
    "DuePlayersResponse": DuePlayersResponse,
    "DuePlayersResponseMeta": DuePlayersResponseMeta,
    "Event": Event,
    "GiftCard": GiftCard,
    "GiftCardBalance": GiftCardBalance,
    "GiftCardResponse": GiftCardResponse,
    "GiftCardsResponse": GiftCardsResponse,
    "GiftCardsResponseMeta": GiftCardsResponseMeta,
    "GiftCardsResponseMetaPagination": GiftCardsResponseMetaPagination,
    "ListingCategory": ListingCategory,
    "ListingPackage": ListingPackage,
    "ListingPackageSale": ListingPackageSale,
    "ListingResponse": ListingResponse,
    "ListingSubcategory": ListingSubcategory,
    "ModelError": ModelError,
    "OfflineCommand": OfflineCommand,
    "OfflineCommandConditions": OfflineCommandConditions,
    "OfflineCommandsResponse": OfflineCommandsResponse,
    "OfflineCommandsResponseMeta": OfflineCommandsResponseMeta,
    "OnlineCommand": OnlineCommand,
    "OnlineCommandConditions": OnlineCommandConditions,
    "OnlineCommandsResponse": OnlineCommandsResponse,
    "OnlineCommandsResponsePlayer": OnlineCommandsResponsePlayer,
    "Package": Package,
    "PackageCategory": PackageCategory,
    "Pagination": Pagination,
    "Payment": Payment,
    "PaymentField": PaymentField,
    "PaymentFieldUsernameValidation": PaymentFieldUsernameValidation,
    "PaymentGateway": PaymentGateway,
    "PaymentNoteRequest": PaymentNoteRequest,
    "PaymentNotesInner": PaymentNotesInner,
    "PaymentPackagesInner": PaymentPackagesInner,
    "PaymentPlayer": PaymentPlayer,
    "PaymentsPage": PaymentsPage,
    "PlayerLookup": PlayerLookup,
    "PlayerLookupPaymentsInner": PlayerLookupPaymentsInner,
    "PlayerLookupPlayer": PlayerLookupPlayer,
    "PlayerPackage": PlayerPackage,
    "PlayerPackagePackage": PlayerPackagePackage,
    "PluginVersion": PluginVersion,
    "Sale": Sale,
    "SaleDiscount": SaleDiscount,
    "SaleEffective": SaleEffective,
    "SalesResponse": SalesResponse,
    "ServerInfo": ServerInfo,
    "TopUpGiftCardRequest": TopUpGiftCardRequest,
    "UpdatePackageRequest": UpdatePackageRequest,
    "UpdatePaymentRequest": UpdatePaymentRequest,
    "WebstoreInformation": WebstoreInformation,
    "WebstoreInformationAnalytics": WebstoreInformationAnalytics,
    "WebstoreInformationAnalyticsInternal": WebstoreInformationAnalyticsInternal,
}

export class ObjectSerializer {
    public static findCorrectType(data: any, expectedType: string) {
        if (data == undefined) {
            return expectedType;
        } else if (primitives.indexOf(expectedType.toLowerCase()) !== -1) {
            return expectedType;
        } else if (expectedType === "Date") {
            return expectedType;
        } else {
            if (enumsMap[expectedType]) {
                return expectedType;
            }

            if (!typeMap[expectedType]) {
                return expectedType; // w/e we don't know the type
            }

            // Check the discriminator
            let discriminatorProperty = typeMap[expectedType].discriminator;
            if (discriminatorProperty == null) {
                return expectedType; // the type does not have a discriminator. use it.
            } else {
                if (data[discriminatorProperty]) {
                    var discriminatorType = data[discriminatorProperty];
                    if(typeMap[discriminatorType]){
                        return discriminatorType; // use the type given in the discriminator
                    } else {
                        return expectedType; // discriminator did not map to a type
                    }
                } else {
                    return expectedType; // discriminator was not present (or an empty string)
                }
            }
        }
    }

    public static serialize(data: any, type: string) {
        if (data == undefined) {
            return data;
        } else if (primitives.indexOf(type.toLowerCase()) !== -1) {
            return data;
        } else if (type.lastIndexOf("Array<", 0) === 0) { // string.startsWith pre es6
            let subType: string = type.replace("Array<", ""); // Array<Type> => Type>
            subType = subType.substring(0, subType.length - 1); // Type> => Type
            let transformedData: any[] = [];
            for (let index = 0; index < data.length; index++) {
                let datum = data[index];
                transformedData.push(ObjectSerializer.serialize(datum, subType));
            }
            return transformedData;
        } else if (type === "Date") {
            return data.toISOString();
        } else {
            if (enumsMap[type]) {
                return data;
            }
            if (!typeMap[type]) { // in case we dont know the type
                return data;
            }

            // Get the actual type of this object
            type = this.findCorrectType(data, type);

            // get the map for the correct type.
            let attributeTypes = typeMap[type].getAttributeTypeMap();
            let instance: {[index: string]: any} = {};
            for (let index = 0; index < attributeTypes.length; index++) {
                let attributeType = attributeTypes[index];
                instance[attributeType.baseName] = ObjectSerializer.serialize(data[attributeType.name], attributeType.type);
            }
            return instance;
        }
    }

    public static deserialize(data: any, type: string) {
        // polymorphism may change the actual type.
        type = ObjectSerializer.findCorrectType(data, type);
        if (data == undefined) {
            return data;
        } else if (primitives.indexOf(type.toLowerCase()) !== -1) {
            return data;
        } else if (type.lastIndexOf("Array<", 0) === 0) { // string.startsWith pre es6
            let subType: string = type.replace("Array<", ""); // Array<Type> => Type>
            subType = subType.substring(0, subType.length - 1); // Type> => Type
            let transformedData: any[] = [];
            for (let index = 0; index < data.length; index++) {
                let datum = data[index];
                transformedData.push(ObjectSerializer.deserialize(datum, subType));
            }
            return transformedData;
        } else if (type === "Date") {
            return new Date(data);
        } else {
            if (enumsMap[type]) {// is Enum
                return data;
            }

            if (!typeMap[type]) { // dont know the type
                return data;
            }
            let instance = new typeMap[type]();
            let attributeTypes = typeMap[type].getAttributeTypeMap();
            for (let index = 0; index < attributeTypes.length; index++) {
                let attributeType = attributeTypes[index];
                instance[attributeType.name] = ObjectSerializer.deserialize(data[attributeType.baseName], attributeType.type);
            }
            return instance;
        }
    }
}

export interface Authentication {
    /**
    * Apply authentication settings to header and query params.
    */
    applyToRequest(requestOptions: localVarRequest.Options): Promise<void> | void;
}

export class HttpBasicAuth implements Authentication {
    public username: string = '';
    public password: string = '';

    applyToRequest(requestOptions: localVarRequest.Options): void {
        requestOptions.auth = {
            username: this.username, password: this.password
        }
    }
}

export class HttpBearerAuth implements Authentication {
    public accessToken: string | (() => string) = '';

    applyToRequest(requestOptions: localVarRequest.Options): void {
        if (requestOptions && requestOptions.headers) {
            const accessToken = typeof this.accessToken === 'function'
                            ? this.accessToken()
                            : this.accessToken;
            requestOptions.headers["Authorization"] = "Bearer " + accessToken;
        }
    }
}

export class ApiKeyAuth implements Authentication {
    public apiKey: string = '';

    constructor(private location: string, private paramName: string) {
    }

    applyToRequest(requestOptions: localVarRequest.Options): void {
        if (this.location == "query") {
            (<any>requestOptions.qs)[this.paramName] = this.apiKey;
        } else if (this.location == "header" && requestOptions && requestOptions.headers) {
            requestOptions.headers[this.paramName] = this.apiKey;
        } else if (this.location == 'cookie' && requestOptions && requestOptions.headers) {
            if (requestOptions.headers['Cookie']) {
                requestOptions.headers['Cookie'] += '; ' + this.paramName + '=' + encodeURIComponent(this.apiKey);
            }
            else {
                requestOptions.headers['Cookie'] = this.paramName + '=' + encodeURIComponent(this.apiKey);
            }
        }
    }
}

export class OAuth implements Authentication {
    public accessToken: string = '';

    applyToRequest(requestOptions: localVarRequest.Options): void {
        if (requestOptions && requestOptions.headers) {
            requestOptions.headers["Authorization"] = "Bearer " + this.accessToken;
        }
    }
}

export class VoidAuth implements Authentication {
    public username: string = '';
    public password: string = '';

    applyToRequest(_: localVarRequest.Options): void {
        // Do nothing
    }
}

export type Interceptor = (requestOptions: localVarRequest.Options) => (Promise<void> | void);
