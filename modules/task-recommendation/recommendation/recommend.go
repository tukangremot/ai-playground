package recommendation

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"uuid"

	"llm"
	"tools"
	"tools/postgres"
	"tools/shopee"
)

// Task represents a raw incoming task before recommendation.
type Task struct {
	ID              uuid.UUID
	UserInstruction string
	Tools           []tools.Tools
}

// LoadEnv loads key=value pairs from a .env file into process environment variables.
func LoadEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

// BuildPrompt loads the prompt template and populates task and tool placeholders.
func BuildPrompt(task *Task, promptPath string) (string, error) {
	tmpl, err := os.ReadFile(promptPath)
	if err != nil {
		return "", fmt.Errorf("read prompt template: %w", err)
	}

	replacer := strings.NewReplacer(
		"{{TASK_ID}}", task.ID.String(),
		"{{USER_INSTRUCTION}}", task.UserInstruction,
		"{{AVAILABLE_TOOLS}}", tools.FormatToolsList(task.Tools),
	)
	return replacer.Replace(string(tmpl)), nil
}

func defaultPromptPath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "prompt/01-task-recommendation.txt"
	}
	return filepath.Join(filepath.Dir(file), "..", "prompt", "01-task-recommendation.txt")
}

// Recommend runs task recommendation for the given instruction using the configured LLM.
func Recommend(ctx context.Context, instruction string) (string, error) {
	res, err := RecommendWithUsage(ctx, instruction, nil)
	if err != nil {
		return "", err
	}
	return res.Content, nil
}

func buildTools(ctx context.Context, selected []string) []tools.Tools {
	want := make(map[string]bool, len(selected))
	for _, s := range selected {
		want[strings.ToLower(strings.TrimSpace(s))] = true
	}
	all := len(want) == 0

	var list []tools.Tools
	if all || want["shopee"] {
		list = append(list, shopee.NewShopee(shopee.NewClient(shopee.Config{
			BaseURL:     os.Getenv("SHOPEE_BASE_URL"),
			PartnerID:   1,
			PartnerKey:  os.Getenv("SHOPEE_PARTNER_KEY"),
			ShopID:      1,
			AccessToken: os.Getenv("SHOPEE_ACCESS_TOKEN"),
		})))
	}

	if all || want["postgres"] {
		pgClient, err := postgres.NewClient(postgres.Config{
			Host:     os.Getenv("POSTGRES_HOST"),
			Port:     os.Getenv("POSTGRES_PORT"),
			User:     os.Getenv("POSTGRES_USER"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DBName:   os.Getenv("POSTGRES_DB"),
			Schema:   os.Getenv("POSTGRES_SCHEMA"),
			SSLMode:  os.Getenv("POSTGRES_SSLMODE"),
		})
		pgTool := postgres.NewPostgres(pgClient)
		if err != nil {
			log.Printf("postgres: init failed: %v", err)
		} else if pg, ok := pgTool.(*postgres.Postgres); ok {
			schemas := splitCSV(os.Getenv("POSTGRES_SCHEMAS"))
			if len(schemas) == 0 {
				schemas = splitCSV(os.Getenv("POSTGRES_SCHEMA"))
			}
			tables := splitCSV(os.Getenv("POSTGRES_TABLES"))
			if summary := inspectPostgresContext(ctx, pgClient, schemas, tables); summary != "" {
				pg.SetSchemaSummary(summary)
			}
		}
		list = append(list, pgTool)
	}
	return list
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func inspectPostgresContext(ctx context.Context, pgClient *postgres.Client, schemas, tables []string) string {
	if os.Getenv("POSTGRES_DB") == "" {
		return ""
	}
	info, err := pgClient.InspectDatabase(ctx, postgres.InspectDatabaseRequest{
		Schemas: schemas,
		Tables:  tables,
	})
	if err != nil {
		log.Printf("postgres: inspection failed: %v", err)
		return ""
	}
	if len(info.Tables) == 0 {
		return fmt.Sprintf("Schemas: %v\nNo tables found.", info.Schemas)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Schemas: %s\nTables:\n", strings.Join(info.Schemas, ", "))
	for _, t := range info.Tables {
		fmt.Fprintf(&b, "- %s.%s (%s)\n", t.Schema, t.Name, t.Type)
		for _, c := range t.Columns {
			nullable := "NOT NULL"
			if c.IsNullable {
				nullable = "NULL"
			}
			fmt.Fprintf(&b, "  - %s (%s, %s)\n", c.Name, c.DataType, nullable)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// RecommendResult holds the LLM response, usage metadata, and final prompt.
type RecommendResult struct {
	Content string
	Usage   llm.Usage
	Prompt  string
}

// RecommendWithUsage runs task recommendation and returns content, LLM usage, and final prompt.
func RecommendWithUsage(ctx context.Context, instruction string, selectedTools []string) (RecommendResult, error) {
	task := &Task{
		ID:              uuid.New(),
		UserInstruction: instruction,
		Tools:           buildTools(ctx, selectedTools),
	}

	prompt, err := BuildPrompt(task, defaultPromptPath())
	if err != nil {
		return RecommendResult{}, err
	}

	llmClient := llm.NewOpenAI(llm.Config{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	})
	chatRes, err := llmClient.ChatWithUsage(ctx, prompt)
	if err != nil {
		return RecommendResult{}, err
	}
	return RecommendResult{
		Content: chatRes.Content,
		Usage:   chatRes.Usage,
		Prompt:  prompt,
	}, nil
}
