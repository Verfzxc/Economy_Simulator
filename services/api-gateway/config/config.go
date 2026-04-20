package config

import "os"

// Config holds all configuration values for api-gateway.
type Config struct {
	ServiceName string
	HTTPPort    string

	AuthServiceURL        string
	CompanyServiceURL     string
	InventoryServiceURL   string
	ProductServiceURL     string
	FactoryServiceURL     string
	MarketServiceURL      string
	MatchingEngineURL     string
	TransactionServiceURL string
	SimulationServiceURL  string
	BotServiceURL         string
	EconomyServiceURL     string
	AnalyticsServiceURL   string
}

// Load reads config from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		ServiceName: getEnv("SERVICE_NAME", "api-gateway"),
		HTTPPort:    getEnv("HTTP_PORT", "8080"),

		AuthServiceURL:        getEnv("AUTH_SERVICE_URL", "http://auth-service:8081"),
		CompanyServiceURL:     getEnv("COMPANY_SERVICE_URL", "http://company-service:8082"),
		InventoryServiceURL:   getEnv("INVENTORY_SERVICE_URL", "http://inventory-service:8083"),
		ProductServiceURL:     getEnv("PRODUCT_SERVICE_URL", "http://product-service:8084"),
		FactoryServiceURL:     getEnv("FACTORY_SERVICE_URL", "http://factory-service:8085"),
		MarketServiceURL:      getEnv("MARKET_SERVICE_URL", "http://market-service:8086"),
		MatchingEngineURL:     getEnv("MATCHING_ENGINE_URL", "http://matching-engine:8087"),
		TransactionServiceURL: getEnv("TRANSACTION_SERVICE_URL", "http://transaction-service:8088"),
		SimulationServiceURL:  getEnv("SIMULATION_SERVICE_URL", "http://simulation-service:8089"),
		BotServiceURL:         getEnv("BOT_SERVICE_URL", "http://bot-service:8090"),
		EconomyServiceURL:     getEnv("ECONOMY_SERVICE_URL", "http://economy-service:8091"),
		AnalyticsServiceURL:   getEnv("ANALYTICS_SERVICE_URL", "http://analytics-service:8092"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
