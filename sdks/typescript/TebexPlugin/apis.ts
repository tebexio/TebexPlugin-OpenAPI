export * from './analyticsApi';
import { AnalyticsApi } from './analyticsApi';
export * from './bansApi';
import { BansApi } from './bansApi';
export * from './checkoutApi';
import { CheckoutApi } from './checkoutApi';
export * from './communityGoalsApi';
import { CommunityGoalsApi } from './communityGoalsApi';
export * from './couponsApi';
import { CouponsApi } from './couponsApi';
export * from './eventsApi';
import { EventsApi } from './eventsApi';
export * from './giftCardsApi';
import { GiftCardsApi } from './giftCardsApi';
export * from './informationApi';
import { InformationApi } from './informationApi';
export * from './listingApi';
import { ListingApi } from './listingApi';
export * from './packagesApi';
import { PackagesApi } from './packagesApi';
export * from './paymentsApi';
import { PaymentsApi } from './paymentsApi';
export * from './platformApi';
import { PlatformApi } from './platformApi';
export * from './playersApi';
import { PlayersApi } from './playersApi';
export * from './queueApi';
import { QueueApi } from './queueApi';
export * from './salesApi';
import { SalesApi } from './salesApi';
import * as http from 'http';

export class HttpError extends Error {
    constructor (public response: http.IncomingMessage, public body: any, public statusCode?: number) {
        super('HTTP request failed');
        this.name = 'HttpError';
    }
}

export { RequestFile } from '../model/models';

export const APIS = [AnalyticsApi, BansApi, CheckoutApi, CommunityGoalsApi, CouponsApi, EventsApi, GiftCardsApi, InformationApi, ListingApi, PackagesApi, PaymentsApi, PlatformApi, PlayersApi, QueueApi, SalesApi];
