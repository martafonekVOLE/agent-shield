package third_party

import (
	"agent-shield/internal/agent-shield/policy"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	ThreatIntelUrl        = "https://threatfox-api.abuse.ch/api/v1/"
	QueryTypeIoc          = "search_ioc"
	DefaultClientTimeout  = 10 * time.Second
	ProviderNameThreatFox = "threatfox"
	queryStatusNoResult   = "no_result"
)

var (
	ErrMarshalPayload   = errors.New("failed to marshal the payload")
	ErrPreparingRequest = errors.New("unable to prepare the request to the TI server")
	ErrSendingRequest   = errors.New("unable to send the request to the TI server")
	ErrInvalidHttpCode  = errors.New("http code is not 200 OK, code: ")
	ErrReadingResponse  = errors.New("unable to read the response from the TI server")
)

type RequestBody struct {
	Query      string `json:"query"`
	SearchTerm string `json:"search_term"`
	ExactMatch bool   `json:"exact_match"`
}

type Response struct {
	QueryStatus string `json:"query_status"`
	ThreatType  string `json:"threat_type"`
}

type ThreatFox struct {
	apiKey     string
	httpClient http.Client
}

func NewThreatFox(apiKey string) *ThreatFox {
	return &ThreatFox{
		apiKey:     apiKey,
		httpClient: http.Client{Timeout: DefaultClientTimeout},
	}
}

func (t *ThreatFox) Name() string { return ProviderNameThreatFox }

// Lookup searches ThreatFox for the host and, if present, the full URL —
// in parallel, first hit wins, the other lookup gets cancelled.
func (t *ThreatFox) Lookup(ctx context.Context, target policy.Target) (*policy.Finding, error) {
	terms := iocTerms(target)
	if len(terms) == 0 {
		return nil, nil
	}

	fns := make([]func(context.Context) (*policy.Finding, error), len(terms))
	for i, term := range terms {
		fns[i] = func(ctx context.Context) (*policy.Finding, error) {
			return t.queryIoc(ctx, term)
		}
	}

	return policy.FirstHit(ctx, fns...)
}

func iocTerms(t policy.Target) []string {
	var terms []string
	if t.Host != "" {
		terms = append(terms, t.Host)
	}
	if t.URL != "" {
		terms = append(terms, t.URL)
	}
	return terms
}

func (t *ThreatFox) queryIoc(ctx context.Context, term string) (*policy.Finding, error) {
	payload := RequestBody{
		Query:      QueryTypeIoc,
		SearchTerm: term,
		ExactMatch: true,
	}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMarshalPayload, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ThreatIntelUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPreparingRequest, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Auth-Key", t.apiKey)

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendingRequest, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %d", ErrInvalidHttpCode, resp.StatusCode)
	}

	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrReadingResponse, err)
	}

	return mapResponseToFinding(response), nil
}

// mapResponseToFinding treats anything other than "ok" as "not found" (per ThreatFox docs).
// Returns nil for "not found" — FirstHit needs nil to mean "keep waiting for the other lookup",
// not just "no match", otherwise the host+URL race stops on whichever finishes first.
func mapResponseToFinding(response Response) *policy.Finding {
	fmt.Print(response.QueryStatus)
	fmt.Print(response.ThreatType)
	if response.QueryStatus == queryStatusNoResult {
		return nil
	}

	return &policy.Finding{
		IsMalicious: true,
		Reason:      &response.ThreatType,
	}
}
