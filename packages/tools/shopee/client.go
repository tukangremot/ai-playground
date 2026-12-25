package shopee

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const defaultBaseURL = "https://partner.shopeemobile.com"

// Config holds the credentials and settings for the Shopee API client.
type Config struct {
	BaseURL     string
	PartnerID   int64
	PartnerKey  string
	ShopID      int64
	AccessToken string
	HTTPClient  *http.Client
}

// Client interacts with the Shopee Open Platform API.
type Client struct {
	baseURL     string
	partnerID   int64
	partnerKey  string
	shopID      int64
	accessToken string
	httpClient  *http.Client
}

// NewClient creates a new Shopee API client from the given Config.
func NewClient(cfg Config) *Client {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{
		baseURL:     baseURL,
		partnerID:   cfg.PartnerID,
		partnerKey:  cfg.PartnerKey,
		shopID:      cfg.ShopID,
		accessToken: cfg.AccessToken,
		httpClient:  httpClient,
	}
}

// sign computes the Shopee HMAC-SHA256 signature for shop-level endpoints.
func (c *Client) sign(path string, timestamp int64) string {
	baseStr := fmt.Sprintf("%d%s%d%s%d", c.partnerID, path, timestamp, c.accessToken, c.shopID)
	mac := hmac.New(sha256.New, []byte(c.partnerKey))
	mac.Write([]byte(baseStr))
	return hex.EncodeToString(mac.Sum(nil))
}

// doRequest executes a signed Shopee API request and decodes the JSON response into out.
func (c *Client) doRequest(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	ts := time.Now().Unix()

	if query == nil {
		query = url.Values{}
	}
	query.Set("partner_id", strconv.FormatInt(c.partnerID, 10))
	query.Set("timestamp", strconv.FormatInt(ts, 10))
	query.Set("access_token", c.accessToken)
	query.Set("shop_id", strconv.FormatInt(c.shopID, 10))
	query.Set("sign", c.sign(path, ts))

	endpoint := fmt.Sprintf("%s%s?%s", c.baseURL, path, query.Encode())

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("shopee api error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	if out != nil {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}
