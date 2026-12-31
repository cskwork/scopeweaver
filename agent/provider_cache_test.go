package agent

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

func cacheTestRequest(t *testing.T, url, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// cacheTestMessages decodes the content blocks of every message in a request body.
func cacheTestMessages(t *testing.T, body string) [][]map[string]json.RawMessage {
	t.Helper()
	var wire struct {
		Messages []struct {
			Content []map[string]json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(body), &wire); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	out := make([][]map[string]json.RawMessage, len(wire.Messages))
	for i, m := range wire.Messages {
		out[i] = m.Content
	}
	return out
}

func TestMarkConversationCacheMarksLastBlockOnly(t *testing.T) {
	raw := `{"model":"claude-x","max_tokens":64,"system":[{"type":"text","text":"static","cache_control":{"type":"ephemeral"}}],` +
		`"messages":[{"role":"user","content":[{"type":"text","text":"start"}]},` +
		`{"role":"assistant","content":[{"type":"text","text":"checking"},{"type":"tool_use","id":"t1","name":"probe","input":{"a":1}}]},` +
		`{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"ok"}]},{"type":"text","text":"continue"}]}]}`
	req := cacheTestRequest(t, "https://api.anthropic.com/v1/messages", raw)
	if err := markConversationCache(req); err != nil {
		t.Fatal(err)
	}
	got := requestBodySnapshot(req)
	// The system block already carries a breakpoint, so drop the last one.
	at := strings.LastIndex(got, conversationCacheMarker)
	if at < 0 || got[:at]+got[at+len(conversationCacheMarker):] != raw {
		t.Fatalf("body changed beyond the inserted marker:\n%s\n%s", raw, got)
	}
	before, after := cacheTestMessages(t, raw), cacheTestMessages(t, got)
	if !reflect.DeepEqual(before[0], after[0]) || !reflect.DeepEqual(before[1], after[1]) {
		t.Fatalf("earlier messages changed: %s", got)
	}
	last := after[2]
	if string(last[1]["cache_control"]) != `{"type":"ephemeral"}` {
		t.Fatalf("last block not marked: %s", got)
	}
	if _, ok := last[0]["cache_control"]; ok {
		t.Fatalf("only the last block may be marked: %s", got)
	}
	delete(last[1], "cache_control")
	if !reflect.DeepEqual(before[2], last) {
		t.Fatalf("last message content changed beyond the marker: %s", got)
	}
	var a, b map[string]json.RawMessage
	json.Unmarshal([]byte(raw), &a)
	json.Unmarshal([]byte(got), &b)
	for _, key := range []string{"model", "max_tokens", "system"} {
		if string(a[key]) != string(b[key]) {
			t.Errorf("%s changed: %s -> %s", key, a[key], b[key])
		}
	}
	if req.ContentLength != int64(len(got)) {
		t.Errorf("ContentLength=%d, body=%d", req.ContentLength, len(got))
	}
	sent, _ := io.ReadAll(req.Body)
	if string(sent) != got {
		t.Errorf("Body and GetBody differ")
	}
}

func TestMarkConversationCacheIsIdempotent(t *testing.T) {
	raw := `{"messages":[{"role":"user","content":[{"type":"text","text":"go"}]}]}`
	req := cacheTestRequest(t, "https://api.anthropic.com/v1/messages", raw)
	if err := markConversationCache(req); err != nil {
		t.Fatal(err)
	}
	first := requestBodySnapshot(req)
	if err := markConversationCache(req); err != nil {
		t.Fatal(err)
	}
	if second := requestBodySnapshot(req); second != first {
		t.Fatalf("retry changed the body:\n%s\n%s", first, second)
	}
	if strings.Count(first, `"cache_control"`) != 1 {
		t.Fatalf("want one breakpoint: %s", first)
	}
}

func TestMarkConversationCacheSkipsUncacheableBlocks(t *testing.T) {
	raw := `{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"probe","input":{}},` +
		`{"type":"thinking","thinking":"x","signature":"s"},{"type":"text","text":"  "}]}]}`
	req := cacheTestRequest(t, "https://api.anthropic.com/v1/messages", raw)
	if err := markConversationCache(req); err != nil {
		t.Fatal(err)
	}
	blocks := cacheTestMessages(t, requestBodySnapshot(req))[0]
	if string(blocks[0]["cache_control"]) != `{"type":"ephemeral"}` {
		t.Fatalf("tool_use not marked: %s", requestBodySnapshot(req))
	}
	for _, b := range blocks[1:] {
		if _, ok := b["cache_control"]; ok {
			t.Fatalf("thinking/empty text must not be marked: %s", requestBodySnapshot(req))
		}
	}
}

func TestMarkConversationCacheLeavesOtherRequestsAlone(t *testing.T) {
	four := `{"tools":[{"name":"a","cache_control":{"type":"ephemeral"}}],"system":[{"type":"text","text":"a","cache_control":{"type":"ephemeral"}},` +
		`{"type":"text","text":"b","cache_control":{"type":"ephemeral"}}],"messages":[{"role":"user","content":[{"type":"text","text":"old","cache_control":{"type":"ephemeral"}}]},` +
		`{"role":"assistant","content":[{"type":"text","text":"new"}]}]}`
	for name, c := range map[string]struct{ url, body string }{
		"other endpoint":   {"https://api.anthropic.com/v1/messages/count_tokens", `{"messages":[{"role":"user","content":[{"type":"text","text":"go"}]}]}`},
		"no messages":      {"https://api.anthropic.com/v1/messages", `{"messages":[]}`},
		"not json":         {"https://api.anthropic.com/v1/messages", `not json`},
		"string content":   {"https://api.anthropic.com/v1/messages", `{"messages":[{"role":"user","content":"go"}]}`},
		"only thinking":    {"https://api.anthropic.com/v1/messages", `{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"x","signature":"s"}]}]}`},
		"breakpoint limit": {"https://api.anthropic.com/v1/messages", four},
		"other path":       {"https://gateway.example/anthropic/v1/chat", `{"messages":[{"role":"user","content":[{"type":"text","text":"go"}]}]}`},
	} {
		t.Run(name, func(t *testing.T) {
			req := cacheTestRequest(t, c.url, c.body)
			if err := markConversationCache(req); err != nil {
				t.Fatal(err)
			}
			if got := requestBodySnapshot(req); got != c.body {
				t.Fatalf("body changed: %s", got)
			}
		})
	}
}

// The prefix of turn N+1 must equal turn N once the moving marker is ignored;
// otherwise the cache written by turn N could never be read back.
func TestMarkConversationCacheKeepsPrefixStableAcrossTurns(t *testing.T) {
	turn1 := `{"messages":[{"role":"user","content":[{"type":"text","text":"start"}]}]}`
	turn2 := `{"messages":[{"role":"user","content":[{"type":"text","text":"start"}]},` +
		`{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"probe","input":{}}]},` +
		`{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"ok"}]}]}]}`
	var marked [2][][]map[string]json.RawMessage
	for i, raw := range []string{turn1, turn2} {
		req := cacheTestRequest(t, "https://api.anthropic.com/v1/messages", raw)
		if err := markConversationCache(req); err != nil {
			t.Fatal(err)
		}
		marked[i] = cacheTestMessages(t, requestBodySnapshot(req))
	}
	first := marked[0][0]
	delete(first[0], "cache_control")
	if !reflect.DeepEqual(first, marked[1][0]) {
		t.Fatalf("turn 2 prefix differs from turn 1: %v vs %v", first, marked[1][0])
	}
}

type cacheProbeTransport struct{ body *string }

func (p cacheProbeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	*p.body = requestBodySnapshot(req)
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}, nil
}

func TestQuotaAwareTransportMarksAnthropicConversationsOnly(t *testing.T) {
	raw := `{"messages":[{"role":"user","content":[{"type":"text","text":"go"}]}]}`
	for name, c := range map[string]struct {
		enabled bool
		want    int
	}{"anthropic": {true, 1}, "other formats": {false, 0}} {
		t.Run(name, func(t *testing.T) {
			var sent string
			transport := quotaAwareTransport{base: cacheProbeTransport{&sent}, cacheConversation: c.enabled}
			resp, err := transport.RoundTrip(cacheTestRequest(t, "https://api.anthropic.com/v1/messages", raw))
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if got := strings.Count(sent, `"cache_control"`); got != c.want {
				t.Fatalf("breakpoints=%d want %d: %s", got, c.want, sent)
			}
		})
	}
}

func TestHTTPClientEnablesConversationCacheForAnthropicFormat(t *testing.T) {
	for format, want := range map[llm.Format]bool{llm.FormatAnthropic: true, llm.FormatOpenAI: false, llm.FormatOpenAIResponses: false} {
		client, err := (Config{Format: format, BaseURL: "https://api.example.com", APIKey: "k", Model: "m"}).HTTPClient()
		if err != nil {
			t.Fatal(err)
		}
		transport, ok := client.Transport.(quotaAwareTransport)
		if !ok {
			t.Fatalf("%s: transport is %T", format, client.Transport)
		}
		if transport.cacheConversation != want {
			t.Errorf("%s: cacheConversation=%v want %v", format, transport.cacheConversation, want)
		}
	}
}

// A message value or a nested tool argument can spell "cache_control" without
// occupying one of the four API breakpoints.
func TestConversationCacheCountsOnlyBlockMetadata(t *testing.T) {
	raw := `{"system":[{"type":"text","text":"system","cache_control":{"type":"ephemeral"}}],"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"abc","name":"fixture","input":{"cache_control":"cache_control"}}]},{"role":"user","content":[{"type":"text","text":"cache_control"}]}]}`
	req := cacheTestRequest(t, "https://api.example.com/v1/messages", raw)
	if err := markConversationCache(req); err != nil {
		t.Fatal(err)
	}
	got := requestBodySnapshot(req)
	if _, ok := cacheTestMessages(t, got)[1][0]["cache_control"]; !ok {
		t.Fatal("message and tool data suppressed the conversation marker")
	}
}
