package registry

import "github.com/okayjosh/schedular/internal/domain/provider"

var DefaultProviders = buildDefaultProviders()

func BuildCatalog() *provider.Catalog {
	return provider.NewCatalog(DefaultProviders)
}

func buildDefaultProviders() []provider.Provider {
	var providers []provider.Provider
	providers = append(providers, airtimeProviders()...)
	providers = append(providers, payoutProviders()...)
	providers = append(providers, smsProviders()...)
	providers = append(providers, newsProviders()...)
	providers = append(providers, foodProviders()...)
	providers = append(providers, bettingProviders()...)
	providers = append(providers, whatsAppProviders()...)
	providers = append(providers, llmProviders()...)
	return providers
}

func airtimeProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"africastalking-airtime",
			"Africa's Talking Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"Send airtime to MTN, Airtel, Glo and 9Mobile with Africa's Talking.",
			"https://africastalking.com/airtime",
		),
		providerEntry(
			"vtu-ng",
			"VTU.ng Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"Local VTU supplier with airtime, data, and TV bundles.",
			"https://vtu.ng/api/",
		),
		providerEntry(
			"reloadly-nigeria-airtime",
			"Reloadly Nigeria Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"Reloadly programmable airtime API covering Nigeria and global markets.",
			"https://operators.reloadly.com/mtn-glo-airtel-9mobile-nigeria-airtime-api/",
		),
		providerEntry(
			"budpay-airtime",
			"BudPay Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"BudPay is a Nigerian fintech offering airtime and wallet APIs.",
			"https://devs.budpay.com/airtime",
		),
		providerEntry(
			"ebills-africa-airtime",
			"eBills Africa Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"eBills Africa bundles airtime, data, cable and betting recharge.",
			"https://ebills.africa/api/",
		),
		providerEntry(
			"mobilevtu-api",
			"Mobilevtu API",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"Mobilevtu exposes a simple HTTP airtime/data top-up API for Nigeria.",
			"https://mobilevtu.com/mobile-topup-api.php",
		),
		providerEntry(
			"mobileairtimeng-api",
			"MobileAirtimeNG API",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"MobileAirtimeNG delivers low latency airtime + data bundles.",
			"https://mobileairtimeng.com/api",
		),
		providerEntry(
			"epins-airtime",
			"ePINs Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"ePINs Nigeria combines airtime vending with bill payment APIs.",
			"https://epins.com.ng/developers/",
		),
		providerEntry(
			"airtimenigeria-api",
			"AirtimeNigeria API",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"AirtimeNigeria offers airtime, data, and bill payment integration.",
			"https://www.airtimenigeria.com/",
		),
		providerEntry(
			"paygold-airtime",
			"PayGold Airtime",
			provider.CategoryAirtime,
			[]provider.ScheduleType{provider.ScheduleAirtimeTopup},
			"PayGold provides airtime, TV & utility APIs for Nigerian networks.",
			"https://paygold.ng/api/",
		),
	}
}

func payoutProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"flutterwave-transfers",
			"Flutterwave Transfers",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"Flutterwave move funds via bank transfers, payouts and sweeps.",
			"https://developer.flutterwave.com/docs/general-transfer-flow",
		),
		providerEntry(
			"paystack-payouts",
			"Paystack Payouts",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"Paystack Transfers API routes money to over 20 banks in Nigeria.",
			"https://paystack.com/docs/api/",
		),
		providerEntry(
			"monnify-disbursements",
			"Monnify Disbursements",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"Monnify wallet disbursements provide single or bulk payouts.",
			"https://developers.monnify.com/docs/disbursements",
		),
		providerEntry(
			"chippercash-network",
			"Chipper Cash Network API",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"Chipper Cash enables multi-market payouts via its Network API.",
			"https://www.chippercash.com/api",
		),
		providerEntry(
			"korapay-payouts",
			"KoraPay (Kora) Payouts",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"KoraPay payout API is aimed at pan-African cross-border settlements.",
			"https://developers.korapay.com/docs/payout-via-api",
		),
		providerEntry(
			"remita-payouts",
			"Remita",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"Remita Interbank and RITS power B2B pay-outs and payroll.",
			"https://api.remita.net/",
		),
		providerEntry(
			"opay-disbursements",
			"OPay Disbursements",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"OPay’s API handles wallet payouts and e-wallet transfers.",
			"https://opay.dev/docs/v1",
		),
		providerEntry(
			"onepipe-payments",
			"OnePipe Payment Gateway",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"OnePipe aggregates multiple payout providers via a single API.",
			"https://v2.docs.onepipe.io/",
		),
		providerEntry(
			"open-payouts",
			"OPEN Payouts",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"OPEN’s payout API is designed for rapid business disbursement.",
			"https://register.open.money/payoutapi/",
		),
		providerEntry(
			"paga-money-transfer",
			"Paga Business Payouts",
			provider.CategoryPayouts,
			[]provider.ScheduleType{provider.ScheduleBankTransfer},
			"Paga’s business API supports bank transfers and bulk cashouts.",
			"https://developer-docs.paga.com/docs/money-transfer-payout",
		),
	}
}

func smsProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"betasms-api",
			"BetaSMS SMS",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"BetaSMS bulk messaging API focused on Nigerian networks.",
			"https://betasms.com/bulk-sms-api-nigeria/",
		),
		providerEntry(
			"arkesel-sms",
			"Arkesel SMS",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Arkesel sells transactional and marketing SMS with DND compliance.",
			"https://arkesel.com/best-bulk-sms-providers-in-nigeria/",
		),
		providerEntry(
			"nigeriabulksms-api",
			"NigeriaBulkSMS",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Nigeria BulkSMS is a local API-first SMS gateway.",
			"https://nigeriabulksms.com",
		),
		providerEntry(
			"yournotify-sms",
			"Yournotify SMS",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Yournotify provides OTP and transactional SMS with SLA reports.",
			"https://yournotify.com/blog/best-bulk-sms-gateway-provider-in-nigeria/",
		),
		providerEntry(
			"multitexter-sms",
			"Multitexter",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Multitexter integrates SMS & USSD via a single API.",
			"https://www.multitexter.com/",
		),
		providerEntry(
			"bulksmsnigeria",
			"BulkSMS Nigeria",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Premium Nigerian SMS service with REST API and DND coverage.",
			"https://www.bulksmsnigeria.com/",
		),
		providerEntry(
			"smslive247",
			"SMSLive247",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"SMSLive247 pioneers enterprise API for OTPs and marketing SMS.",
			"https://kashgain.net/blog/top-bulk-sms-service-providers-in-nigeria/",
		),
		providerEntry(
			"smsprovider-ng",
			"SMSProvider Nigeria",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"SMSProvider brings a developer-centric SMS API for Nigeria.",
			"https://smsprovider.com.ng/sms-api-for-nigeria/",
		),
		providerEntry(
			"twilio-sms",
			"Twilio SMS",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Twilio delivers global SMS with programmable routes, opt-ins.",
			"https://www.twilio.com/en-us/sms/pricing/ng",
		),
		providerEntry(
			"plivo-sms",
			"Plivo SMS",
			provider.CategorySMS,
			[]provider.ScheduleType{provider.ScheduleSMSMessage},
			"Plivo supports SMS and voice notifications with high deliverability.",
			"https://www.plivo.com/sms/pricing/ng/",
		),
	}
}

func newsProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"newsapi",
			"NewsAPI",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"NewsAPI aggregates headlines from thousands of publishers.",
			"https://newsapi.org/docs/endpoints/top-headlines",
		),
		providerEntry(
			"mediastack",
			"Mediastack",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"Mediastack delivers real-time and historical news JSON data.",
			"https://mediastack.com/documentation",
		),
		providerEntry(
			"webzio",
			"Webz.io (Webhose)",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"Webz.io provides enterprise grade news/news data APIs.",
			"https://webz.io/blog/news-api/best-news-apis-list/",
		),
		providerEntry(
			"newsdata",
			"Newsdata.io",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"Newsdata.io has free and paid tiers with archive coverage.",
			"https://newsdata.io/blog/best-news-api/",
		),
		providerEntry(
			"guardian",
			"The Guardian Open Platform",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"The Guardian exposes article APIs with historical archives.",
			"https://open-platform.theguardian.com/documentation/",
		),
		providerEntry(
			"gdelt",
			"GDELT DOC 2.0",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"GDELT DOC 2.0 indexes global news with powerful filtering.",
			"https://blog.gdeltproject.org/gdelt-doc-2-0-api-debuts/",
		),
		providerEntry(
			"currentsapi",
			"Currents News API",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"Currents API surfaces news in 70+ countries with free tiers.",
			"https://currentsapi.services/en/docs/",
		),
		providerEntry(
			"contextualweb",
			"ContextualWeb News",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"ContextualWeb includes news and web search via a single API.",
			"https://contextualweb.io/web-search-api/documentation/",
		),
		providerEntry(
			"eventregistry",
			"Event Registry",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"Event Registry curates AI-enriched events & sentiments.",
			"https://eventregistry.org/",
		),
		providerEntry(
			"newsapiai",
			"NewsAPI.ai",
			provider.CategoryNews,
			[]provider.ScheduleType{provider.ScheduleNewsDigest},
			"NewsAPI.ai adds enrichment on top of headline and article APIs.",
			"https://newsapi.ai/blog/best-news-api-comparison-2025/",
		),
	}
}

func foodProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"mealme",
			"MealMe Ordering API",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"MealMe aggregates menus & delivery partners for global restaurants.",
			"https://www.mealme.ai/",
		),
		providerEntry(
			"gloriafood",
			"GloriaFood Online Ordering",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"GloriaFood exposes Food Ordering APIs for restaurants.",
			"https://www.gloriafood.com/restaurant-ordering-system-with-food-ordering-api",
		),
		providerEntry(
			"kitchenhub",
			"KitchenHub Food API",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"KitchenHub connects POS, Uber Eats, DoorDash & other services.",
			"https://www.trykitchenhub.com/developer",
		),
		providerEntry(
			"shipday",
			"Shipday Delivery API",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"Shipday manages delivery, routes, and driver status updates.",
			"https://www.shipday.com/post/food-delivery-api-extend-your-apps",
		),
		providerEntry(
			"deliverect",
			"Deliverect POS API",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"Deliverect unifies restaurant POS with delivery platforms.",
			"https://developers.deliverect.com/docs/getting-started",
		),
		providerEntry(
			"sinqro",
			"Sinqro Food & Delivery",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"Sinqro standardizes orders between POS, marketplaces, and couriers.",
			"https://developer.sinqro.com/",
		),
		providerEntry(
			"ubereats",
			"Uber Eats Marketplace",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"Uber Eats Marketplace API handles menus, orders and deliveries.",
			"https://developer.uber.com/docs/eats/introduction",
		),
		providerEntry(
			"doordash-drive",
			"DoorDash Drive API",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"DoorDash Drive API orchestrates delivery logistics for merchants.",
			"https://developer.doordash.com/en-US/docs/drive/tutorials/get_started/",
		),
		providerEntry(
			"parseur-food",
			"Parseur Food Delivery API",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"Parseur extracts food order data from emails and webhooks.",
			"https://parseur.com/use-case/food-delivery-api",
		),
		providerEntry(
			"deliveroo",
			"Deliveroo Retail Platform",
			provider.CategoryFood,
			[]provider.ScheduleType{provider.ScheduleFoodOrder},
			"Deliveroo Retail connects POS systems with Deliveroo menus/orders.",
			"https://api-docs.deliveroo.com/docs/introduction",
		),
	}
}

func bettingProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"oddsapi",
			"The Odds API",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"The Odds API aggregates live and pre-match lines from 250+ bookmakers.",
			"https://the-odds-api.com/liveapi/guides/v4/",
		),
		providerEntry(
			"sportmonks-odds",
			"SportMonks Odds",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"SportMonks tracks premium football odds and market history.",
			"https://www.sportmonks.com/football-api/premium-odds-feed/",
		),
		providerEntry(
			"betfair",
			"Betfair Exchange API",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"Betfair offers programmatic access to exchange odds and betting.",
			"https://docs.developer.betfair.com",
		),
		providerEntry(
			"sportradar",
			"Sportradar Sports API",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"Sportradar supplies licensed odds, statistics, and event metadata.",
			"https://developer.sportradar.com/getting-started/docs/get-started",
		),
		providerEntry(
			"pinnacle-odds",
			"Pinnacle API",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"Pinnacle publishes market odds via REST endpoints.",
			"https://github.com/pinnacleapi/pinnacleapi-documentation",
		),
		providerEntry(
			"betinvest-oddsfeed",
			"Betinvest Odds Feed",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"Betinvest Odds Feed powers pre-match and live odds for operators.",
			"https://www.betinvest.com/oddsfeed",
		),
		providerEntry(
			"oddsjam",
			"OddsJam API",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"OddsJam publishes arbitrage and steam odds data via API.",
			"https://developer.oddsjam.com/",
		),
		providerEntry(
			"geniussports-odds",
			"Genius Sports Odds",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"Genius Sports delivers official league odds data.",
			"https://www.geniussports.com/content-hub/odds-api-explained/",
		),
		providerEntry(
			"sportsdataio-odds",
			"SportsDataIO Odds",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"SportsDataIO supplies pre-match and live odds across leagues.",
			"https://sportsdata.io/live-odds-api",
		),
		providerEntry(
			"oddsfeed",
			"OddsFeed API",
			provider.CategoryBettingOdds,
			[]provider.ScheduleType{provider.ScheduleBetReminder},
			"OddsFeed provides multiple bookmaker feeds with high uptime.",
			"https://oddsfeed.s88platform.com/",
		),
	}
}

func whatsAppProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"meta-whatsapp",
			"Meta WhatsApp Business API",
			provider.CategoryWhatsApp,
			[]provider.ScheduleType{provider.ScheduleWhatsApp},
			"Meta’s WhatsApp API enables business messaging & templates.",
			"https://developers.facebook.com/docs/whatsapp",
		),
		providerEntry(
			"twilio-whatsapp",
			"Twilio WhatsApp",
			provider.CategoryWhatsApp,
			[]provider.ScheduleType{provider.ScheduleWhatsApp},
			"Twilio offers programmable WhatsApp messaging with templates.",
			"https://www.twilio.com/docs/whatsapp/api",
		),
		providerEntry(
			"vonage-whatsapp",
			"Vonage WhatsApp API",
			provider.CategoryWhatsApp,
			[]provider.ScheduleType{provider.ScheduleWhatsApp},
			"Vonage Messages API handles SMS, WhatsApp, and Viber channels.",
			"https://developer.vonage.com/messaging/whatsapp/overview",
		),
	}
}

func llmProviders() []provider.Provider {
	return []provider.Provider{
		providerEntry(
			"openai-llm",
			"OpenAI",
			provider.CategoryLLM,
			[]provider.ScheduleType{provider.ScheduleLLMPrompt},
			"ChatGPT and OpenAI large models via RESTful prompts.",
			"https://platform.openai.com/docs/guides/chat",
		),
		providerEntry(
			"gemini-llm",
			"Google Gemini",
			provider.CategoryLLM,
			[]provider.ScheduleType{provider.ScheduleLLMPrompt},
			"Gemini models accessible through Google’s generative AI APIs.",
			"https://developers.generativeai.google",
		),
		providerEntry(
			"anthropic-claude",
			"Anthropic Claude",
			provider.CategoryLLM,
			[]provider.ScheduleType{provider.ScheduleLLMPrompt},
			"Anthropic’s Claude models expose text generation APIs.",
			"https://console.anthropic.com/docs/api",
		),
	}
}

func defaultAPIKeyFields() []provider.ConnectionField {
	return []provider.ConnectionField{
		{Name: "api_key", Label: "API Key", Secret: true, Required: true},
		{Name: "api_secret", Label: "API Secret", Secret: true, Required: false},
	}
}

func providerEntry(key, display string, category provider.Category, scheduleTypes []provider.ScheduleType, description, doc string) provider.Provider {
	return provider.Provider{
		Key:                    key,
		Category:               category,
		DisplayName:            display,
		RequiresConnection:     true,
		ConnectionFields:       defaultAPIKeyFields(),
		SupportedScheduleTypes: scheduleTypes,
		Description:            description,
		DocumentationURL:       doc,
	}
}
