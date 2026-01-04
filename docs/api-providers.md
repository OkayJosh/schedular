# API provider directory (2025)

This reference captures the key airtime, payout, SMS, news, food, betting odds, WhatsApp, and LLM APIs that the schedular platform can connect to. Each entry links to published documentation and summarizes how to obtain API access.

## 1. Airtime APIs
1. **Africa’s Talking Airtime** – [africastalking.com/airtime](https://africastalking.com/airtime). Sign up, verify business details, and obtain an API key with test credit for development.
2. **VTU.ng API** – [vtu.ng/api](https://vtu.ng/api/). Create a VTU account, fund the wallet, and use your user/pass credentials to authenticate every POST/GET call.
3. **Reloadly Nigeria Airtime** – [operators.reloadly.com](https://operators.reloadly.com/mtn-glo-airtel-9mobile-nigeria-airtime-api/). Register, request a production key, and switch from sandbox to live after WHITELISTing your IP.
4. **BudPay Airtime** – [devs.budpay.com/airtime](https://devs.budpay.com/airtime). Generate a Bearer token from the BudPay dashboard and include the required HMAC signature.
5. **eBills Africa** – [ebills.africa/api](https://ebills.africa/api/). Merchant approvals and wallet funding unlock airtime, data, and betting recharge endpoints.
6. **Mobilevtu** – [mobilevtu.com/mobile-topup-api.php](https://mobilevtu.com/mobile-topup-api.php). Authenticate with `userid`/`pass` and request a `token` for each session call.
7. **MobileAirtimeNG** – [mobileairtimeng.com/api](https://mobileairtimeng.com/api). API key + password flow, with endpoint URLs in the published docs.
8. **ePINs** – [epins.com.ng/developers](https://epins.com.ng/developers/). Provide business verification to receive an API key for VTU/e-pin vending.
9. **AirtimeNigeria** – [airtimenigeria.com](https://www.airtimenigeria.com/). Request API integration with your account manager and obtain sandbox credentials before moving live.
10. **PayGold Airtime** – [paygold.ng/api](https://paygold.ng/api/). Obtain `api_key` from dashboard to access airtime, data, TV and utility pricing endpoints.

## 2. Payout APIs
1. **Flutterwave Transfers** – [developer.flutterwave.com/docs/general-transfer-flow](https://developer.flutterwave.com/docs/general-transfer-flow). Use your `secret_key` to initiate single or bulk bank transfers.
2. **Paystack Payouts** – [paystack.com/docs/api/](https://paystack.com/docs/api/). Create a Paystack account, request transfer permissions, and use the Transfers API with your secret key.
3. **Monnify Disbursements** – [developers.monnify.com/docs/disbursements](https://developers.monnify.com/docs/disbursements). Enable the disbursement product, fund your wallet, and submit payouts with JWT-authenticated headers.
4. **Chipper Cash Network API** – [chippercash.com/api](https://www.chippercash.com/api). Submit the merchant application form, get API credentials, and start pushing payouts across multiple currencies.
5. **KoraPay Payouts** – [developers.korapay.com/docs/payout-via-api](https://developers.korapay.com/docs/payout-via-api). Apply for the payout scope, collect API keys, and manage transfers to bank accounts or mobile money wallets.
6. **Remita Interbank** – [api.remita.net](https://api.remita.net/). Register as a Remita partner, generate API keys, and embed the `request`/`hash` workflow described in the docs.
7. **OPay Disbursements** – [opay.dev/docs/v1](https://opay.dev/docs/v1). Obtain merchant credentials and call the wallet disbursement endpoints with signed headers.
8. **OnePipe Payments** – [v2.docs.onepipe.io](https://v2.docs.onepipe.io/). Connect to OnePipe’s aggregation layer, exchange credentials, and route payouts through partner banks.
9. **OPEN Payouts API** – [register.open.money/payoutapi](https://register.open.money/payoutapi/). Authorize a payout application and secure API keys to reach OPEN’s direct channels.
10. **Paga Money Transfer** – [developer-docs.paga.com/docs/money-transfer-payout](https://developer-docs.paga.com/docs/money-transfer-payout). Paga Business accounts can use the secure REST endpoints with hashed credentials.

## 3. SMS APIs
1. **BetaSMS** – [betasms.com/bulk-sms-api-nigeria](https://betasms.com/bulk-sms-api-nigeria/). Register to receive HTTP/SMPP credentials for Nigerian operator coverage.
2. **Arkesel SMS** – [arkesel.com/best-bulk-sms-providers-in-nigeria](https://arkesel.com/best-bulk-sms-providers-in-nigeria/). Apply for a business account, enable DND delivery, and fetch the API token.
3. **NigeriaBulkSMS** – [nigeriabulksms.com](https://nigeriabulksms.com). Signup form yields API key + a dedicated sender ID on approval.
4. **Yournotify** – [yournotify.com/blog/best-bulk-sms-gateway-provider-in-nigeria](https://yournotify.com/blog/best-bulk-sms-gateway-provider-in-nigeria/). Acquire transactional/OTP credentials after verifying your entity.
5. **Multitexter** – [multitexter.com](https://www.multitexter.com/). Developer-friendly REST API uses API key + signature; documentation includes DND handling.
6. **BulkSMS Nigeria** – [bulksmsnigeria.com](https://www.bulksmsnigeria.com/). Corporate portal yields API key and lives data for compliance.
7. **SMSLive247** – [kashgain.net/blog/top-bulk-sms-service-providers-in-nigeria](https://kashgain.net/blog/top-bulk-sms-service-providers-in-nigeria/). Signup provides API tokens for marketing and transactional flows.
8. **SMSProvider Nigeria** – [smsprovider.com.ng/sms-api-for-nigeria](https://smsprovider.com.ng/sms-api-for-nigeria/). Generate API credentials after verifying mailing list and usage.
9. **Twilio SMS** – [twilio.com/en-us/sms/pricing/ng](https://www.twilio.com/en-us/sms/pricing/ng). Twilio provides a free trial plus programmable WhatsApp/SMS channels; use account SID/secret to authenticate.
10. **Plivo SMS** – [plivo.com/sms/pricing/ng](https://www.plivo.com/sms/pricing/ng/). Plivo gives API key/secret to send OTPs globally and track delivery.

## 4. News APIs
1. **NewsAPI** – [newsapi.org/docs/endpoints/top-headlines](https://newsapi.org/docs/endpoints/top-headlines). Get a free key and upgrade quotas for production dashboards.
2. **Mediastack** – [mediastack.com/documentation](https://mediastack.com/documentation). Sign up for a free API key, then request higher tiers for additional calls.
3. **Webz.io** – [webz.io/blog/news-api/best-news-apis-list/](https://webz.io/blog/news-api/best-news-apis-list/). Apply for an enterprise account to access web/news/dark web coverage.
4. **Newsdata.io** – [newsdata.io/blog/best-news-api/](https://newsdata.io/blog/best-news-api/). Earn a free key with limited requests and switch to self-serve paid plans for higher daily volume.
5. **The Guardian Open Platform** – [open-platform.theguardian.com/documentation](https://open-platform.theguardian.com/documentation/). Register for a key (free for non-commercial) and manage query limits via the dashboard.
6. **GDELT DOC 2.0** – [blog.gdeltproject.org/gdelt-doc-2-0-api-debuts](https://blog.gdeltproject.org/gdelt-doc-2-0-api-debuts/). Use the `doc` API to search the archive; no signup required but rate-limited.
7. **Currents API** – [currentsapi.services/en/docs](https://currentsapi.services/en/docs/). Obtain an API key via signup; they provide both free and paid plans.
8. **ContextualWeb News** – [contextualweb.io/web-search-api/documentation](https://contextualweb.io/web-search-api/documentation/). Request a RapidAPI key for news-specific endpoints and filter by language/source.
9. **Event Registry** – [eventregistry.org](https://eventregistry.org/). Register for developer keys to fetch curated events/articles with sentiment metadata.
10. **NewsAPI.ai** – [newsapi.ai/blog/best-news-api-comparison-2025](https://newsapi.ai/blog/best-news-api-comparison-2025/). Join their platform to get enriched news feeds plus entity extraction.

## 5. Food & Delivery APIs
1. **MealMe API** – [mealme.ai](https://www.mealme.ai/). Aggregate menus/orders from 1M+ restaurants; sign up for sandbox keys and follow API docs for order placement.
2. **GloriaFood Ordering** – [gloriafood.com/restaurant-ordering-system-with-food-ordering-api](https://www.gloriafood.com/restaurant-ordering-system-with-food-ordering-api). Request API key under the restaurant account to manage menus/orders.
3. **KitchenHub** – [trykitchenhub.com/developer](https://www.trykitchenhub.com/developer). Developer portal outlines authentication for syncing merchants, menus, and delivery partners.
4. **Shipday Delivery API** – [shipday.com/post/food-delivery-api-extend-your-apps](https://www.shipday.com/post/food-delivery-api-extend-your-apps). API key creation happens via the dashboard for dispatch/routing automation.
5. **Deliverect API** – [developers.deliverect.com/docs/getting-started](https://developers.deliverect.com/docs/getting-started). Request credentials for your business, then use OAuth scopes to sync orders, menus, and dispatch notifications.
6. **Sinqro** – [developer.sinqro.com](https://developer.sinqro.com/). Integrate with the Sinqro platform to push orders between POS, marketplace, and courier partners.
7. **Uber Eats Marketplace** – [developer.uber.com/docs/eats/introduction](https://developer.uber.com/docs/eats/introduction). Request production API access, obtain OAuth credentials, and test with the sandbox.
8. **DoorDash Drive API** – [developer.doordash.com/en-US/docs/drive/tutorials/get_started](https://developer.doordash.com/en-US/docs/drive/tutorials/get_started/). Generate API keys via DoorDash Partner console and use the Drive/Marketplace endpoints.
9. **Parseur Food Delivery API** – [parseur.com/use-case/food-delivery-api](https://parseur.com/use-case/food-delivery-api). Parse order confirmation emails to produce structured payloads that can trigger schedules.
10. **Deliveroo Retail Platform** – [api-docs.deliveroo.com/docs/introduction](https://api-docs.deliveroo.com/docs/introduction). Register for Deliveroo Partner access to manage menus and order webhooks.

## 6. Betting Odds APIs
1. **The Odds API** – [the-odds-api.com/liveapi/guides/v4/](https://the-odds-api.com/liveapi/guides/v4/). Sign up for a free key and upgrade with usage-based tiers.
2. **SportMonks Premium Odds** – [sportmonks.com/football-api/premium-odds-feed](https://www.sportmonks.com/football-api/premium-odds-feed/). Acquire API credentials and choose soccer or other sports coverage.
3. **Betfair Exchange API** – [docs.developer.betfair.com](https://docs.developer.betfair.com). Complete Know-Your-Customer checks, request API keys, and subscribe to exchange data.
4. **Sportradar Odds API** – [developer.sportradar.com/getting-started/docs/get-started](https://developer.sportradar.com/getting-started/docs/get-started). Contact Sportradar for trial credentials, then use the sandbox before production.
5. **Pinnacle API** – [github.com/pinnacleapi/pinnacleapi-documentation](https://github.com/pinnacleapi/pinnacleapi-documentation). Apply for affiliate access; profitable referrals keep the live odds feed enabled.
6. **Betinvest Odds Feed** – [betinvest.com/oddsfeed](https://www.betinvest.com/oddsfeed). Request documentation to get streaming odds and risk management dashboards.
7. **OddsJam API** – [developer.oddsjam.com](https://developer.oddsjam.com/). Subscribe to the OddsJam API for arbitrage detection and positive-EV signals.
8. **Genius Sports Odds** – [geniussports.com/content-hub/odds-api-explained](https://www.geniussports.com/content-hub/odds-api-explained/). Reach out for entitlements to official league feeds.
9. **SportsDataIO Odds** – [sportsdata.io/live-odds-api](https://sportsdata.io/live-odds-api). Choose your leagues, request API keys, and manage usage via their developer portal.
10. **OddsFeed API** – [oddsfeed.s88platform.com](https://oddsfeed.s88platform.com/). Integrate the streaming odds API for live updates from dozens of sportsbooks.

## 7. WhatsApp connectors
1. **Meta WhatsApp Business API** – [developers.facebook.com/docs/whatsapp](https://developers.facebook.com/docs/whatsapp). Whitelist business profiles, submit templates, and use API keys with Webhooks.
2. **Twilio WhatsApp** – [twilio.com/docs/whatsapp/api](https://www.twilio.com/docs/whatsapp/api). Register, verify phone numbers, and use Twilio API keys to send template or session messages.
3. **Vonage Messages API (WhatsApp)** – [developer.vonage.com/messaging/whatsapp/overview](https://developer.vonage.com/messaging/whatsapp/overview). Apply for WhatsApp Business approval and provide credentials for the Vonage Messaging API.

## 8. LLM connectors
1. **OpenAI / ChatGPT** – [platform.openai.com/docs/guides/chat](https://platform.openai.com/docs/guides/chat). Generate API keys and configure models like GPT-4 for scheduled prompts.
2. **Google Gemini** – [developers.generativeai.google](https://developers.generativeai.google). Enable the Gemini API, configure credentials, and set up IAM service accounts.
3. **Anthropic Claude** – [console.anthropic.com/docs/api](https://console.anthropic.com/docs/api). Obtain an API key, select Claude-3 or Claude-2, and schedule prompt executions.
