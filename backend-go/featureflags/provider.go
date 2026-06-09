package featureflags

import (
	"log"
	"os"
	"time"

	goFeatureFlag "github.com/open-feature/go-sdk-contrib/providers/go-feature-flag/pkg"
	"github.com/open-feature/go-sdk/openfeature"

	devcycle "github.com/devcyclehq/go-server-sdk/v2"

	"github.com/open-feature/toggle-shop/backend-go/config"
)

var clientName = "toggle-shop"
var Client = openfeature.NewClient(clientName)

func Setup(cfg *config.Config) error {
	// Create a new OpenFeature provider
	// We initialize the provider with the GoFeatureFlag provider only once for the whole application.
	provider, err := getGoFeatureFlagProvider()
	if err != nil {
		return err
	}

	if err := openfeature.SetNamedProviderAndWait(clientName, provider); err != nil {
		return err
	}

	log.Printf("OpenFeature provider registered")
	return nil
}

func getGoFeatureFlagProvider() (openfeature.FeatureProvider, error) {
	return goFeatureFlag.NewProvider(goFeatureFlag.ProviderOptions{
		Endpoint:                  "http://localhost:1031",
		EvaluationType:            goFeatureFlag.EvaluationTypeInProcess,
		FlagChangePollingInterval: 1 * time.Second,
	})
}

func getDevCycleProvider() (openfeature.FeatureProvider, error) {
	options := devcycle.Options{
		EnableCloudBucketing:    false,
		EnableEdgeDB:            false,
		EventFlushIntervalMS:    30 * time.Second,
		ConfigPollingIntervalMS: 1 * time.Minute,
	}
	sdk, err := devcycle.NewClient(os.Getenv("DEVCYCLE_SERVER_SDK_KEY"), &options)
	if err != nil {
		return nil, err
	}
	return sdk.OpenFeatureProvider(), nil
}
