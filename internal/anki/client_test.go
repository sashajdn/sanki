package anki

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// newTestServer returns an httptest.Server that decodes the AnkiConnect
// request, hands it to `handleRequest`, and writes whatever JSON the handler
// returns. The result must be JSON-encodable (or a `json.RawMessage` to send
// a literal). When `handleRequest` sets `errorMessage`, the server writes
// AnkiConnect's `{result: null, error: "..."}` envelope.
func newTestServer(
	t *testing.T,
	handleRequest func(action string, params json.RawMessage) (result any, errorMessage string),
) *httptest.Server {
	t.Helper()

	mockServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, incomingRequest *http.Request) {
		requestBodyBytes, readErr := io.ReadAll(incomingRequest.Body)
		if readErr != nil {
			t.Fatalf("read request body: %v", readErr)
		}

		var ankiConnectRequest struct {
			Action  string          `json:"action"`
			Version int             `json:"version"`
			Params  json.RawMessage `json:"params"`
		}
		if unmarshalErr := json.Unmarshal(requestBodyBytes, &ankiConnectRequest); unmarshalErr != nil {
			t.Fatalf("unmarshal request: %v", unmarshalErr)
		}

		if ankiConnectRequest.Version != 6 {
			t.Errorf("expected version 6 in request, got %d", ankiConnectRequest.Version)
		}

		resultValue, errorMessage := handleRequest(ankiConnectRequest.Action, ankiConnectRequest.Params)

		responseEnvelope := map[string]any{
			"result": resultValue,
			"error":  nil,
		}
		if errorMessage != "" {
			responseEnvelope["error"] = errorMessage
		}

		responseWriter.Header().Set("Content-Type", "application/json")
		if encodeErr := json.NewEncoder(responseWriter).Encode(responseEnvelope); encodeErr != nil {
			t.Fatalf("encode response: %v", encodeErr)
		}
	}))

	t.Cleanup(mockServer.Close)
	return mockServer
}

func TestPing_ReturnsAnkiConnectVersion(t *testing.T) {
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		if action != "version" {
			t.Errorf("expected action 'version', got %q", action)
		}
		return 6, ""
	})

	client := NewClient(mockServer.URL)

	receivedVersion, callErr := client.Ping()
	if callErr != nil {
		t.Fatalf("Ping returned error: %v", callErr)
	}
	if receivedVersion != 6 {
		t.Errorf("expected version 6, got %d", receivedVersion)
	}
}

func TestPing_PropagatesAnkiConnectErrorMessage(t *testing.T) {
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		return nil, "collection is not open"
	})

	client := NewClient(mockServer.URL)

	_, callErr := client.Ping()
	if callErr == nil {
		t.Fatalf("expected error, got nil")
	}
	if !strings.Contains(callErr.Error(), "collection is not open") {
		t.Errorf("expected error to wrap AnkiConnect message, got: %v", callErr)
	}
}

func TestGuiDeckReview_PassesDeckNameAndReturnsSuccess(t *testing.T) {
	var capturedDeckName string
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		if action != "guiDeckReview" {
			t.Errorf("expected 'guiDeckReview', got %q", action)
		}
		var paramsStruct struct {
			Name string `json:"name"`
		}
		if unmarshalErr := json.Unmarshal(params, &paramsStruct); unmarshalErr != nil {
			t.Fatalf("unmarshal params: %v", unmarshalErr)
		}
		capturedDeckName = paramsStruct.Name
		return true, ""
	})

	client := NewClient(mockServer.URL)

	didStart, startErr := client.GuiDeckReview("Japanese::Core2k")
	if startErr != nil {
		t.Fatalf("GuiDeckReview: %v", startErr)
	}
	if capturedDeckName != "Japanese::Core2k" {
		t.Errorf("deck name not forwarded; got %q", capturedDeckName)
	}
	if !didStart {
		t.Errorf("expected success flag true")
	}
}

func TestGuiCurrentCard_FlattensFieldsAndExposesScheduling(t *testing.T) {
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		if action != "guiCurrentCard" {
			t.Errorf("expected 'guiCurrentCard', got %q", action)
		}
		return map[string]any{
			"cardId":     1001,
			"note":       99,
			"deckName":   "Japanese::Core2k",
			"modelName":  "Japanese-Sentence",
			"question":   "<div>猫</div>",
			"answer":     "<div>ねこ — cat</div>",
			"fields": map[string]any{
				"Expression": map[string]any{"value": "猫", "order": 0},
				"Reading":    map[string]any{"value": "ねこ", "order": 1},
			},
			"fieldOrder":  0,
			"buttons":     []int{1, 2, 3, 4},
			"nextReviews": []string{"10m", "1.2d", "2.5d", "3.2d"},
			"type":        2,
			"queue":       2,
			"due":         18750,
			"interval":    12,
			"factor":      2500,
		}, ""
	})

	client := NewClient(mockServer.URL)

	fetchedCard, fetchErr := client.GuiCurrentCard()
	if fetchErr != nil {
		t.Fatalf("GuiCurrentCard: %v", fetchErr)
	}

	if fetchedCard.CardID != 1001 {
		t.Errorf("CardID: got %d, want 1001", fetchedCard.CardID)
	}
	if fetchedCard.Fields["Expression"] != "猫" || fetchedCard.Fields["Reading"] != "ねこ" {
		t.Errorf("fields not flattened correctly: %v", fetchedCard.Fields)
	}
	if fetchedCard.Interval != 12 || fetchedCard.Factor != 2500 {
		t.Errorf("scheduling fields wrong: interval=%d factor=%d", fetchedCard.Interval, fetchedCard.Factor)
	}
	if !reflect.DeepEqual(fetchedCard.Buttons, []int{1, 2, 3, 4}) {
		t.Errorf("buttons: got %v", fetchedCard.Buttons)
	}
}

func TestGuiCurrentCard_ReturnsErrorWhenNullResult(t *testing.T) {
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		return nil, ""
	})

	client := NewClient(mockServer.URL)

	_, fetchErr := client.GuiCurrentCard()
	if fetchErr != ErrNoReviewInProgress {
		t.Errorf("expected ErrNoReviewInProgress, got %v", fetchErr)
	}
}

func TestGuiAnswerCard_PassesEaseAndReturnsSuccess(t *testing.T) {
	var capturedEase int
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		if action != "guiAnswerCard" {
			t.Errorf("expected 'guiAnswerCard', got %q", action)
		}
		var paramsStruct struct {
			Ease int `json:"ease"`
		}
		if unmarshalErr := json.Unmarshal(params, &paramsStruct); unmarshalErr != nil {
			t.Fatalf("unmarshal params: %v", unmarshalErr)
		}
		capturedEase = paramsStruct.Ease
		return true, ""
	})

	client := NewClient(mockServer.URL)

	didAnswer, submitErr := client.GuiAnswerCard(3)
	if submitErr != nil {
		t.Fatalf("GuiAnswerCard: %v", submitErr)
	}
	if capturedEase != 3 {
		t.Errorf("ease not forwarded; got %d", capturedEase)
	}
	if !didAnswer {
		t.Errorf("expected success flag true")
	}
}

func TestGuiAnswerCard_RejectsOutOfRangeEase(t *testing.T) {
	client := NewClient("http://127.0.0.1:1") // not contacted

	_, submitErr := client.GuiAnswerCard(5)
	if submitErr == nil || !strings.Contains(submitErr.Error(), "ease must be between") {
		t.Errorf("expected ease-range error, got %v", submitErr)
	}
}

func TestRetrieveMediaFile_DecodesBase64(t *testing.T) {
	originalContent := []byte{0x49, 0x44, 0x33, 0x04, 0x00} // arbitrary bytes
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		if action != "retrieveMediaFile" {
			t.Errorf("expected 'retrieveMediaFile', got %q", action)
		}
		return base64.StdEncoding.EncodeToString(originalContent), ""
	})

	client := NewClient(mockServer.URL)

	decodedBytes, fetchErr := client.RetrieveMediaFile("sentence.mp3")
	if fetchErr != nil {
		t.Fatalf("RetrieveMediaFile: %v", fetchErr)
	}
	if !reflect.DeepEqual(decodedBytes, originalContent) {
		t.Errorf("decoded bytes differ: got %v, want %v", decodedBytes, originalContent)
	}
}

func TestRetrieveMediaFile_ReturnsNilWhenAnkiReportsMissing(t *testing.T) {
	mockServer := newTestServer(t, func(action string, params json.RawMessage) (any, string) {
		return false, ""
	})

	client := NewClient(mockServer.URL)

	missingFileBytes, fetchErr := client.RetrieveMediaFile("does-not-exist.mp3")
	if fetchErr != nil {
		t.Fatalf("RetrieveMediaFile: %v", fetchErr)
	}
	if missingFileBytes != nil {
		t.Errorf("expected nil for missing file, got %d bytes", len(missingFileBytes))
	}
}
