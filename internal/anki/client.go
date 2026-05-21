package anki

import (
	"bytes"
	"encoding/base64"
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

// MinSupportedAnkiConnectVersion is the lowest AnkiConnect API version we've
// verified. All actions we use have been stable since v6 (2018).
const MinSupportedAnkiConnectVersion = 6

// Card type constants for interval preview logic.
const (
	CardTypeNew        = 0
	CardTypeLearning   = 1
	CardTypeReview     = 2
	CardTypeRelearning = 3
)

// CardInfo holds scheduling state needed for interval previews. We keep
// this even though we don't use findCards/cardsInfo anymore, because the
// interval preview logic (in internal/review) expects these fields.
type CardInfo struct {
	Type     int
	Queue    int
	Interval int
	Factor   int
}

// GuiCard mirrors the payload returned by AnkiConnect's `guiCurrentCard`
// action, with field values flattened from `{value, order}` to plain strings.
type GuiCard struct {
	CardID      int64             `json:"card_id"`
	NoteID      int64             `json:"note_id"`
	DeckName    string            `json:"deck_name"`
	ModelName   string            `json:"model_name"`
	Question    string            `json:"question"`
	Answer      string            `json:"answer"`
	Fields      map[string]string `json:"fields"`
	FieldOrder  int               `json:"field_order"`
	Buttons     []int             `json:"buttons"`
	NextReviews []string          `json:"next_reviews"`
	// Type: 0=new, 1=learning, 2=review, 3=relearning.
	Type int `json:"type"`
	// Queue: 0=new, 1=learn, 2=review, 3=day-learn, -1=suspended, -2=buried.
	Queue int `json:"queue"`
	// Due: for review cards, days since collection creation.
	Due int64 `json:"due"`
	// Interval is in days for review cards, seconds for learning cards.
	Interval int `json:"interval"`
	// Factor is Anki's ease factor × 1000 (e.g. 2500 = 250% = SM2 default).
	Factor int `json:"factor"`
}

// GuiDeckReview puts Anki into review mode for the named deck. Returns true
// when AnkiConnect reports the switch succeeded.
func (c *Client) GuiDeckReview(deckName string) (bool, error) {
	params := map[string]string{"name": deckName}

	rawResult, callErr := c.call("guiDeckReview", params)
	if callErr != nil {
		return false, callErr
	}

	var didStartReview bool
	if unmarshalErr := json.Unmarshal(rawResult, &didStartReview); unmarshalErr != nil {
		return false, fmt.Errorf("parse guiDeckReview result: %w", unmarshalErr)
	}

	return didStartReview, nil
}

// GuiCurrentCard fetches the card currently displayed in Anki's review pane.
// Returns ErrNoReviewInProgress when AnkiConnect responds with `null`.
func (c *Client) GuiCurrentCard() (*GuiCard, error) {
	rawResult, callErr := c.call("guiCurrentCard", nil)
	if callErr != nil {
		return nil, callErr
	}

	if len(rawResult) == 0 || bytes.Equal(bytes.TrimSpace(rawResult), []byte("null")) {
		return nil, ErrNoReviewInProgress
	}

	var ankiConnectPayload struct {
		CardID      int64  `json:"cardId"`
		Note        int64  `json:"note"`
		DeckName    string `json:"deckName"`
		ModelName   string `json:"modelName"`
		Question    string `json:"question"`
		Answer      string `json:"answer"`
		Fields      map[string]struct {
			Value string `json:"value"`
			Order int    `json:"order"`
		} `json:"fields"`
		FieldOrder  int      `json:"fieldOrder"`
		Buttons     []int    `json:"buttons"`
		NextReviews []string `json:"nextReviews"`
		Type        int      `json:"type"`
		Queue       int      `json:"queue"`
		Due         int64    `json:"due"`
		Interval    int      `json:"interval"`
		Factor      int      `json:"factor"`
	}

	if unmarshalErr := json.Unmarshal(rawResult, &ankiConnectPayload); unmarshalErr != nil {
		return nil, fmt.Errorf("parse guiCurrentCard result: %w", unmarshalErr)
	}

	flattenedFields := make(map[string]string, len(ankiConnectPayload.Fields))
	for fieldName, fieldEntry := range ankiConnectPayload.Fields {
		flattenedFields[fieldName] = fieldEntry.Value
	}

	return &GuiCard{
		CardID:      ankiConnectPayload.CardID,
		NoteID:      ankiConnectPayload.Note,
		DeckName:    ankiConnectPayload.DeckName,
		ModelName:   ankiConnectPayload.ModelName,
		Question:    ankiConnectPayload.Question,
		Answer:      ankiConnectPayload.Answer,
		Fields:      flattenedFields,
		FieldOrder:  ankiConnectPayload.FieldOrder,
		Buttons:     ankiConnectPayload.Buttons,
		NextReviews: ankiConnectPayload.NextReviews,
		Type:        ankiConnectPayload.Type,
		Queue:       ankiConnectPayload.Queue,
		Due:         ankiConnectPayload.Due,
		Interval:    ankiConnectPayload.Interval,
		Factor:      ankiConnectPayload.Factor,
	}, nil
}

// GuiShowAnswer flips the current review card to its answer side.
func (c *Client) GuiShowAnswer() (bool, error) {
	rawResult, callErr := c.call("guiShowAnswer", nil)
	if callErr != nil {
		return false, callErr
	}

	var didShowAnswer bool
	if unmarshalErr := json.Unmarshal(rawResult, &didShowAnswer); unmarshalErr != nil {
		return false, fmt.Errorf("parse guiShowAnswer result: %w", unmarshalErr)
	}

	return didShowAnswer, nil
}

// GuiAnswerCard grades the current card with an Anki ease button:
//
//	1 = Again, 2 = Hard, 3 = Good, 4 = Easy.
//
// Returns true when Anki accepted the grade and advanced to the next card.
// AnkiConnect requires the answer to already be revealed; callers should
// invoke GuiShowAnswer first.
func (c *Client) GuiAnswerCard(easeButton int) (bool, error) {
	if easeButton < 1 || easeButton > 4 {
		return false, fmt.Errorf("ease must be between 1 and 4, got %d", easeButton)
	}

	params := map[string]int{"ease": easeButton}

	rawResult, callErr := c.call("guiAnswerCard", params)
	if callErr != nil {
		return false, callErr
	}

	var didAcceptAnswer bool
	if unmarshalErr := json.Unmarshal(rawResult, &didAcceptAnswer); unmarshalErr != nil {
		return false, fmt.Errorf("parse guiAnswerCard result: %w", unmarshalErr)
	}

	return didAcceptAnswer, nil
}

// ErrNoReviewInProgress is returned when `guiCurrentCard` produces a `null`
// result, meaning Anki is not currently on a review screen.
var ErrNoReviewInProgress = fmt.Errorf("no review in progress")

// RetrieveMediaFile pulls a media file (image, audio, etc.) from Anki's
// collection.media folder and returns the decoded bytes.
// Returns (nil, nil) when AnkiConnect reports the file does not exist
// (it returns the JSON literal `false` in that case).
func (c *Client) RetrieveMediaFile(filename string) ([]byte, error) {
	params := map[string]string{"filename": filename}

	rawResult, callErr := c.call("retrieveMediaFile", params)
	if callErr != nil {
		return nil, callErr
	}

	// AnkiConnect returns `false` for missing files and a base64 string otherwise.
	trimmedResult := bytes.TrimSpace(rawResult)
	if bytes.Equal(trimmedResult, []byte("false")) {
		return nil, nil
	}

	var base64EncodedContent string
	if unmarshalErr := json.Unmarshal(rawResult, &base64EncodedContent); unmarshalErr != nil {
		return nil, fmt.Errorf("parse retrieveMediaFile result: %w", unmarshalErr)
	}

	decodedBytes, decodeErr := base64.StdEncoding.DecodeString(base64EncodedContent)
	if decodeErr != nil {
		return nil, fmt.Errorf("decode media base64: %w", decodeErr)
	}

	return decodedBytes, nil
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
