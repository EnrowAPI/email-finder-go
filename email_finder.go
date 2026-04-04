package emailfinder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const baseURL = "https://api.enrow.io"

// FindEmailParams contains the parameters for a single email search.
type FindEmailParams struct {
	FullName       string                 `json:"fullname"`
	CompanyDomain  string                 `json:"company_domain,omitempty"`
	CompanyName    string                 `json:"company_name,omitempty"`
	Custom         map[string]interface{} `json:"custom,omitempty"`
	CountryCode    string                 `json:"-"`
	RetrieveGender *bool                  `json:"-"`
	Webhook        string                 `json:"-"`
}

// FindEmailsSearch represents a single search entry within a bulk request.
type FindEmailsSearch struct {
	FullName      string                 `json:"fullname"`
	CompanyDomain string                 `json:"company_domain,omitempty"`
	CompanyName   string                 `json:"company_name,omitempty"`
	Custom        map[string]interface{} `json:"custom,omitempty"`
}

// FindEmailsParams contains the parameters for a bulk email search.
type FindEmailsParams struct {
	Searches       []FindEmailsSearch `json:"searches"`
	CountryCode    string             `json:"-"`
	RetrieveGender *bool              `json:"-"`
	Webhook        string             `json:"-"`
}

// EmailResult represents the response from a single email search.
type EmailResult struct {
	ID            string `json:"id"`
	Email         string `json:"email,omitempty"`
	Qualification string `json:"qualification,omitempty"`
	Status        string `json:"status,omitempty"`
	Message       string `json:"message,omitempty"`
	CreditsUsed   int    `json:"creditsUsed,omitempty"`
}

// BulkEmailResult represents the response from initiating a bulk search.
type BulkEmailResult struct {
	BatchID     string `json:"batchId"`
	Total       int    `json:"total"`
	Status      string `json:"status"`
	CreditsUsed int    `json:"creditsUsed,omitempty"`
}

// BulkEmailResults represents the response from retrieving bulk search results.
type BulkEmailResults struct {
	BatchID     string        `json:"batchId"`
	Status      string        `json:"status"`
	Total       int           `json:"total"`
	Completed   int           `json:"completed,omitempty"`
	CreditsUsed int           `json:"creditsUsed,omitempty"`
	Results     []EmailResult `json:"results,omitempty"`
}

func request(apiKey, method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, baseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Message != "" {
			return nil, fmt.Errorf("%s", errResp.Message)
		}
		return nil, fmt.Errorf("API error %d", resp.StatusCode)
	}

	return respBody, nil
}

type settings struct {
	CountryCode    string `json:"country_code,omitempty"`
	RetrieveGender *bool  `json:"retrieve_gender,omitempty"`
	Webhook        string `json:"webhook,omitempty"`
}

// FindEmail starts a single email search and returns the initial result.
func FindEmail(apiKey string, params FindEmailParams) (*EmailResult, error) {
	body := map[string]interface{}{
		"fullname": params.FullName,
	}
	if params.CompanyDomain != "" {
		body["company_domain"] = params.CompanyDomain
	}
	if params.CompanyName != "" {
		body["company_name"] = params.CompanyName
	}
	if params.Custom != nil {
		body["custom"] = params.Custom
	}
	if params.CountryCode != "" || params.Webhook != "" || params.RetrieveGender != nil {
		s := settings{}
		if params.CountryCode != "" {
			s.CountryCode = params.CountryCode
		}
		if params.RetrieveGender != nil {
			s.RetrieveGender = params.RetrieveGender
		}
		if params.Webhook != "" {
			s.Webhook = params.Webhook
		}
		body["settings"] = s
	}

	data, err := request(apiKey, http.MethodPost, "/email/find/single", body)
	if err != nil {
		return nil, err
	}

	var result EmailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &result, nil
}

// GetEmailResult retrieves the result of a previously started single email search.
func GetEmailResult(apiKey string, id string) (*EmailResult, error) {
	data, err := request(apiKey, http.MethodGet, "/email/find/single?id="+id, nil)
	if err != nil {
		return nil, err
	}

	var result EmailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &result, nil
}

// FindEmails starts a bulk email search and returns the batch info.
func FindEmails(apiKey string, params FindEmailsParams) (*BulkEmailResult, error) {
	searches := make([]map[string]interface{}, len(params.Searches))
	for i, s := range params.Searches {
		entry := map[string]interface{}{
			"fullname": s.FullName,
		}
		if s.CompanyDomain != "" {
			entry["company_domain"] = s.CompanyDomain
		}
		if s.CompanyName != "" {
			entry["company_name"] = s.CompanyName
		}
		if s.Custom != nil {
			entry["custom"] = s.Custom
		}
		searches[i] = entry
	}

	body := map[string]interface{}{
		"searches": searches,
	}
	if params.CountryCode != "" || params.Webhook != "" || params.RetrieveGender != nil {
		s := settings{}
		if params.CountryCode != "" {
			s.CountryCode = params.CountryCode
		}
		if params.RetrieveGender != nil {
			s.RetrieveGender = params.RetrieveGender
		}
		if params.Webhook != "" {
			s.Webhook = params.Webhook
		}
		body["settings"] = s
	}

	data, err := request(apiKey, http.MethodPost, "/email/find/bulk", body)
	if err != nil {
		return nil, err
	}

	var result BulkEmailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &result, nil
}

// GetEmailResults retrieves the results of a previously started bulk email search.
func GetEmailResults(apiKey string, id string) (*BulkEmailResults, error) {
	data, err := request(apiKey, http.MethodGet, "/email/find/bulk?id="+id, nil)
	if err != nil {
		return nil, err
	}

	var result BulkEmailResults
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &result, nil
}
