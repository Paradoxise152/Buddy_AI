package llm

import (
	"strings"

	"github.com/sashabaranov/go-openai"
)

type Client struct {
	client *openai.Client
}

func NewClient(endpoint, apiKey, deployment, apiVersion string) *Client {
	config := openai.DefaultAzureConfig(apiKey, endpoint)

	if deployment != "" {
		config.AzureModelMapperFunc = func(model string) string {
			// If model is not specified or matches deployment, use deployment
			// In Azure OpenAI, you usually invoke a specific deployment
			return deployment
		}
	}

	if apiVersion != "" {
		config.APIVersion = apiVersion
	}

	// Fallback to standard OpenAI if endpoint doesn't look like Azure (optional check,
	// but here we just rely on the inputs. If endpoint is empty, standard openai can be used)
	if endpoint == "" {
		config = openai.DefaultConfig(apiKey)
	} else if !strings.Contains(endpoint, "azure.com") {
		// If endpoint is provided but not azure, maybe it's a proxy or enterprise gateway
		config = openai.DefaultConfig(apiKey)
		config.BaseURL = endpoint
	}

	return &Client{
		client: openai.NewClientWithConfig(config),
	}
}

func (c *Client) GetClient() *openai.Client {
	return c.client
}
