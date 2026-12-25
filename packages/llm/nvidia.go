package llm

const (
	defaultNVIDIABaseURL = "https://integrate.api.nvidia.com/v1"
	defaultNVIDIAModel   = "meta/llama-3.1-70b-instruct"
)

// NewNVIDIA creates an LLM Client backed by NVIDIA NIM.
func NewNVIDIA(cfg Config) Client {
	return newChatCompletionClient(cfg, defaultNVIDIABaseURL, defaultNVIDIAModel)
}
