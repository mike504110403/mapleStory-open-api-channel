package maple

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	baseURL = "https://open.api.nexon.com/maplestorytw/v1"
	apiKeyHeader = "x-nxopen-api-key"
)

// Client 是 MapleStory Taiwan Open API 的 HTTP 客戶端
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// NewClient 建立 API 客戶端
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// get 發送 GET 請求並將回應解析至 dest
func (c *Client) get(ctx context.Context, path string, params map[string]string, dest any) error {
	u, err := url.Parse(baseURL + path)
	if err != nil {
		return fmt.Errorf("maple: 無效路徑 %s: %w", path, err)
	}

	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("maple: 建立請求失敗: %w", err)
	}
	req.Header.Set(apiKeyHeader, c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("maple: 請求失敗: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("maple: 讀取回應失敗: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		if jsonErr := json.Unmarshal(body, &apiErr); jsonErr == nil && apiErr.ErrorDetail.Name != "" {
			return &apiErr
		}
		return fmt.Errorf("maple: API 回傳 HTTP %d", resp.StatusCode)
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("maple: 解析回應失敗: %w", err)
	}
	return nil
}

// APIError 對應 Nexon API 的錯誤回應格式
type APIError struct {
	ErrorDetail struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	} `json:"error"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("maple API 錯誤 [%s]: %s", e.ErrorDetail.Name, e.ErrorDetail.Message)
}
