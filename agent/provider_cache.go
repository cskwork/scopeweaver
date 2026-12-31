package agent

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// Anthropic allows at most four cache breakpoints per request.
const anthropicMaxCacheBreakpoints = 4

// conversationCacheMarker is spliced in before the closing brace of a content
// block. Removing it restores the original request body byte for byte.
const conversationCacheMarker = `,"cache_control":{"type":"ephemeral"}`

// markConversationCache puts a cache breakpoint on the last cacheable content
// block of the last message of an Anthropic Messages request.
//
// Norma only marks the static system prefix, so the conversation history, which
// grows every turn and is replayed in full, is billed as fresh input each time.
// A breakpoint at the end of the conversation makes each request write the
// whole prefix to the cache, and the next request (same prefix plus the new
// turn) read it back.
//
// The marker is inserted into the existing bytes; nothing else is re-encoded,
// so the history stays byte-identical from one turn to the next apart from the
// marker itself. The body is left untouched when it is not a Messages request,
// when no block can carry a breakpoint, when the breakpoint is already there
// (retries), or when the request already has the maximum number of breakpoints.
func markConversationCache(req *http.Request) error {
	if req.Method != http.MethodPost || req.URL == nil || !strings.HasSuffix(req.URL.Path, "/v1/messages") {
		return nil
	}
	raw := []byte(requestBodySnapshot(req))
	if len(raw) == 0 || atCacheLimit(raw) {
		return nil
	}
	at, ok := conversationCacheOffset(raw)
	if !ok {
		return nil
	}
	data := make([]byte, 0, len(raw)+len(conversationCacheMarker))
	data = append(data, raw[:at]...)
	data = append(data, conversationCacheMarker...)
	data = append(data, raw[at:]...)
	if req.Body != nil {
		_ = req.Body.Close()
	}
	req.Body = io.NopCloser(bytes.NewReader(data))
	req.ContentLength = int64(len(data))
	req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data)), nil }
	return nil
}

// Only direct block metadata consumes the API allowance. A message can
// mention "cache_control", and tool inputs and schemas can use that key too.
func atCacheLimit(raw []byte) bool {
	// Norma marshals plain field names. Avoid another full decode when even
	// the count including user-supplied data is below the limit.
	if bytes.Count(raw, []byte(`"cache_control"`)) < anthropicMaxCacheBreakpoints {
		return false
	}
	type block struct {
		Marker json.RawMessage `json:"cache_control"`
	}
	var body struct {
		Tools    []block `json:"tools"`
		System   []block `json:"system"`
		Messages []struct {
			Content []block `json:"content"`
		} `json:"messages"`
		Marker json.RawMessage `json:"cache_control"`
	}
	if json.Unmarshal(raw, &body) != nil {
		return true
	}
	count := 0
	if body.Marker != nil {
		count++
	}
	add := func(blocks []block) {
		for _, b := range blocks {
			if b.Marker != nil {
				count++
			}
		}
	}
	add(body.Tools)
	add(body.System)
	for _, msg := range body.Messages {
		add(msg.Content)
	}
	return count >= anthropicMaxCacheBreakpoints
}

// conversationCacheOffset returns the offset of the closing brace of the block
// that should carry the breakpoint.
func conversationCacheOffset(raw []byte) (int, bool) {
	messages, ok := jsonField(raw, "messages")
	if !ok {
		return 0, false
	}
	elems, ok := jsonElements(raw, messages)
	if !ok || len(elems) == 0 {
		return 0, false
	}
	content, ok := jsonField(raw[:elems[len(elems)-1].end], "content", elems[len(elems)-1].start)
	if !ok {
		return 0, false
	}
	blocks, ok := jsonElements(raw, content)
	if !ok {
		// A bare string is shorthand for one text block; norma never sends it
		// and it cannot carry a breakpoint without being re-encoded.
		return 0, false
	}
	for i := len(blocks) - 1; i >= 0; i-- {
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw[blocks[i].start:blocks[i].end], &fields) != nil {
			return 0, false
		}
		if !cacheableBlock(fields) {
			continue
		}
		if _, marked := fields["cache_control"]; marked {
			return 0, false
		}
		return blocks[i].end - 1, true
	}
	return 0, false
}

type jsonSpan struct{ start, end int }

// jsonField locates the value of a top-level key of the JSON object that
// starts at from (default 0) in data.
func jsonField(data []byte, key string, from ...int) (jsonSpan, bool) {
	base := 0
	if len(from) > 0 {
		base = from[0]
	}
	dec := json.NewDecoder(bytes.NewReader(data[base:]))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return jsonSpan{}, false
	}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return jsonSpan{}, false
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return jsonSpan{}, false
		}
		if name == key {
			end := base + int(dec.InputOffset())
			return jsonSpan{end - len(value), end}, true
		}
	}
	return jsonSpan{}, false
}

// jsonElements locates the elements of the JSON array at span in data.
func jsonElements(data []byte, span jsonSpan) ([]jsonSpan, bool) {
	dec := json.NewDecoder(bytes.NewReader(data[span.start:span.end]))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return nil, false
	}
	var out []jsonSpan
	for dec.More() {
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, false
		}
		end := span.start + int(dec.InputOffset())
		out = append(out, jsonSpan{end - len(value), end})
	}
	return out, true
}

// cacheableBlock reports whether a content block may carry cache_control.
// Thinking blocks cannot, and neither can an empty text block.
func cacheableBlock(fields map[string]json.RawMessage) bool {
	var kind string
	_ = json.Unmarshal(fields["type"], &kind)
	switch kind {
	case "thinking", "redacted_thinking", "":
		return false
	case "text":
		var text string
		_ = json.Unmarshal(fields["text"], &text)
		return strings.TrimSpace(text) != ""
	}
	return true
}
