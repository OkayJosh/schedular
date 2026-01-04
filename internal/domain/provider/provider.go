package provider

// Category groups connectors that share the same capability class.
type Category string

const (
	CategoryAirtime     Category = "AIRTIME"
	CategoryPayouts     Category = "PAYOUTS"
	CategorySMS         Category = "SMS"
	CategoryNews        Category = "NEWS"
	CategoryFood        Category = "FOOD"
	CategoryBettingOdds Category = "BETTING_ODDS"
	CategoryWhatsApp    Category = "WHATSAPP"
	CategoryLLM         Category = "LLM"
)

// ScheduleType enumerates the different schedule executions supported by the platform.
type ScheduleType string

const (
	ScheduleAirtimeTopup ScheduleType = "AIRTIME_TOPUP"
	ScheduleBankTransfer ScheduleType = "BANK_TRANSFER"
	ScheduleSMSMessage   ScheduleType = "SMS_MESSAGE"
	ScheduleNewsDigest   ScheduleType = "NEWS_DIGEST"
	ScheduleFoodOrder    ScheduleType = "FOOD_ORDER"
	ScheduleBetReminder  ScheduleType = "BET_REMINDER"
	ScheduleWhatsApp     ScheduleType = "WHATSAPP_MESSAGE"
	ScheduleLLMPrompt    ScheduleType = "LLM_PROMPT"
)

// ConnectionField describes the credentials required by a provider.
type ConnectionField struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Secret      bool   `json:"secret"`
	Required    bool   `json:"required"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	Hint        string `json:"hint,omitempty"`
}

// Provider describes a connector that can execute schedules or provide data.
type Provider struct {
	Key                    string            `json:"key"`
	Category               Category          `json:"category"`
	DisplayName            string            `json:"display_name"`
	RequiresConnection     bool              `json:"requires_connection"`
	ConnectionFields       []ConnectionField `json:"connection_fields,omitempty"`
	SupportedScheduleTypes []ScheduleType    `json:"supported_schedule_types"`
	Description            string            `json:"description,omitempty"`
	Endpoint               string            `json:"endpoint,omitempty"`
	DocumentationURL       string            `json:"documentation_url,omitempty"`
}

// Catalog holds all registered providers.
type Catalog struct {
	providers map[string]Provider
}

// NewCatalog creates an empty catalog.
func NewCatalog(items []Provider) *Catalog {
	c := &Catalog{providers: make(map[string]Provider, len(items))}
	for _, p := range items {
		c.providers[p.Key] = p
	}
	return c
}

// All returns every provider.
func (c *Catalog) All() []Provider {
	result := make([]Provider, 0, len(c.providers))
	for _, p := range c.providers {
		result = append(result, p)
	}
	return result
}

// Find returns a provider by key.
func (c *Catalog) Find(key string) (Provider, bool) {
	p, ok := c.providers[key]
	return p, ok
}

// SupportsScheduleTypeWithoutConnection returns true if all providers that can run the
// schedule type do not require an explicit user connection.
func (c *Catalog) SupportsScheduleTypeWithoutConnection(t ScheduleType) bool {
	for _, p := range c.providers {
		if !p.RequiresConnection && isSupported(p.SupportedScheduleTypes, t) {
			return true
		}
	}
	return false
}

func isSupported(list []ScheduleType, candidate ScheduleType) bool {
	for _, entry := range list {
		if entry == candidate {
			return true
		}
	}
	return false
}
