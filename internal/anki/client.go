package anki

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	url        string
	httpClient *http.Client
}

func NewClient(url string) *Client {
	return &Client{
		url: url,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type request struct {
	Action  string      `json:"action"`
	Version int         `json:"version"`
	Params  interface{} `json:"params,omitempty"`
}

type response struct {
	Result json.RawMessage `json:"result"`
	Error  *string         `json:"error"`
}

func (c *Client) call(action string, params interface{}) (json.RawMessage, error) {
	req := request{
		Action:  action,
		Version: 6,
		Params:  params,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(c.url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var r response
	if err := json.Unmarshal(respBody, &r); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if r.Error != nil {
		return nil, fmt.Errorf("anki error: %s", *r.Error)
	}

	return r.Result, nil
}

func (c *Client) Ping() (int, error) {
	result, err := c.call("version", nil)
	if err != nil {
		return 0, err
	}

	var version int
	if err := json.Unmarshal(result, &version); err != nil {
		return 0, fmt.Errorf("parse version: %w", err)
	}

	return version, nil
}

func (c *Client) DeckNames() ([]string, error) {
	result, err := c.call("deckNames", nil)
	if err != nil {
		return nil, err
	}

	var decks []string
	if err := json.Unmarshal(result, &decks); err != nil {
		return nil, fmt.Errorf("parse decks: %w", err)
	}

	return decks, nil
}

type AddNoteParams struct {
	Deck  string
	Front string
	Back  string
	Tags  []string
}

func (c *Client) AddNote(params AddNoteParams) (int64, error) {
	if params.Tags == nil {
		params.Tags = []string{}
	}

	note := map[string]interface{}{
		"note": map[string]interface{}{
			"deckName":  params.Deck,
			"modelName": "Basic",
			"fields": map[string]string{
				"Front": params.Front,
				"Back":  params.Back,
			},
			"tags": params.Tags,
			"options": map[string]interface{}{
				"allowDuplicate": false,
			},
		},
	}

	result, err := c.call("addNote", note)
	if err != nil {
		return 0, err
	}

	var noteID int64
	if err := json.Unmarshal(result, &noteID); err != nil {
		return 0, fmt.Errorf("parse note ID: %w", err)
	}

	return noteID, nil
}

func (c *Client) CreateDeck(name string) (int64, error) {
	params := map[string]string{"deck": name}

	result, err := c.call("createDeck", params)
	if err != nil {
		return 0, err
	}

	var deckID int64
	if err := json.Unmarshal(result, &deckID); err != nil {
		return 0, fmt.Errorf("parse deck ID: %w", err)
	}

	return deckID, nil
}
