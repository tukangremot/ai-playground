package llm

const (
	defaultOpenAIBaseURL = "https://api.openai.com/v1"
	defaultOpenAIModel   = "gpt-4o-mini"
)

// NewOpenAI creates an LLM Client backed by OpenAI.
func NewOpenAI(cfg Config) Client {
	return newChatCompletionClient(cfg, defaultOpenAIBaseURL, defaultOpenAIModel)
}
