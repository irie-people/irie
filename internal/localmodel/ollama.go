// Package localmodel runs coding agents on local models (DESIGN §6.1,
// §6.3). It talks to an Ollama server, estimates what a model takes in
// memory at a context, weighs that against what the machine has, and checks
// a model before an agent is spawned on it, so that an agent never runs on a
// context too short for its instructions or on a machine that cannot hold
// its model.
package localmodel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Ollama is a client of one Ollama server's API.
type Ollama struct {
	URL  string       // such as http://127.0.0.1:11435
	HTTP *http.Client // nil = http.DefaultClient; every call takes a context
}

// APIError is a reply other than 200 OK.
type APIError struct {
	Status int
	Msg    string
}

func (e *APIError) Error() string {
	if e.Msg == "" {
		return fmt.Sprintf("ollama: HTTP %d", e.Status)
	}
	return "ollama: " + e.Msg
}

// NotFound reports whether err is Ollama's answer that a model is not there.
func NotFound(err error) bool {
	var e *APIError
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

func (o Ollama) client() *http.Client {
	if o.HTTP != nil {
		return o.HTTP
	}
	return http.DefaultClient
}

func (o Ollama) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(o.URL, "/")+path, r)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := o.client().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		var e struct {
			Error any `json:"error"`
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		msg := strings.TrimSpace(string(b))
		if json.Unmarshal(b, &e) == nil && e.Error != nil {
			// Ollama's own API says {"error":"…"}; its Anthropic API says
			// {"error":{"message":"…"}}.
			switch v := e.Error.(type) {
			case string:
				msg = v
			case map[string]any:
				if m, ok := v["message"].(string); ok {
					msg = m
				}
			}
		}
		return nil, &APIError{Status: resp.StatusCode, Msg: msg}
	}
	return resp, nil
}

func (o Ollama) call(ctx context.Context, method, path string, body, out any) error {
	resp, err := o.do(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Version is GET /api/version.
func (o Ollama) Version(ctx context.Context) (string, error) {
	var v struct {
		Version string `json:"version"`
	}
	err := o.call(ctx, http.MethodGet, "/api/version", nil, &v)
	return v.Version, err
}

// Model is one model the server has, from GET /api/tags.
type Model struct {
	Name     string
	Size     int64 // on disk, in bytes: the weights
	Digest   string
	Modified time.Time
	Params   string // such as 9.7B
	Quant    string // such as Q4_K_M
	Remote   bool   // a cloud model, which runs on someone else's machine
}

// Models is GET /api/tags.
func (o Ollama) Models(ctx context.Context) ([]Model, error) {
	var v struct {
		Models []struct {
			Name       string    `json:"name"`
			Size       int64     `json:"size"`
			Digest     string    `json:"digest"`
			ModifiedAt time.Time `json:"modified_at"`
			Remote     string    `json:"remote_model"`
			RemoteHost string    `json:"remote_host"`
			Details    struct {
				ParameterSize     string `json:"parameter_size"`
				QuantizationLevel string `json:"quantization_level"`
			} `json:"details"`
		} `json:"models"`
	}
	if err := o.call(ctx, http.MethodGet, "/api/tags", nil, &v); err != nil {
		return nil, err
	}
	out := make([]Model, 0, len(v.Models))
	for _, m := range v.Models {
		out = append(out, Model{
			Name: m.Name, Size: m.Size, Digest: m.Digest, Modified: m.ModifiedAt,
			Params: m.Details.ParameterSize, Quant: m.Details.QuantizationLevel,
			Remote: m.Remote != "" || m.RemoteHost != "",
		})
	}
	return out, nil
}

// Info is what POST /api/show says about a model.
type Info struct {
	Capabilities []string
	Context      int // the longest context the model was trained for; 0 when unknown
	// What its context cache takes per token: the K/V heads of each layer
	// that keeps a cache, and each head's key and value width.
	KVHeads  []int
	KeyLen   int
	ValueLen int
	// Layers that attend to a sliding window keep only its last tokens:
	// their K/V heads, one entry per such layer, and the window in tokens.
	SWAHeads []int
	Window   int
	// Runner is the engine Ollama runs it on (details.runner): "llamacpp"
	// for a GGUF model, "mlx" for one in Apple's MLX format, such as the
	// nvfp4 builds Ollama pulls for some tags on Apple silicon; "" when
	// Ollama does not say.
	Runner string
}

// RunnerMLX is Ollama's name for its MLX engine.
const RunnerMLX = "mlx"

// Tools reports whether the model can call tools, which a coding agent
// needs.
func (i Info) Tools() bool { return slices.Contains(i.Capabilities, "tools") }

// Chats reports whether the model answers a prompt at all, the capability
// Ollama names completion. One that only embeds or decides, such as an
// embedding model or a classifier, can never run an agent. A server that
// names no capabilities is not taken to deny it.
func (i Info) Chats() bool {
	return len(i.Capabilities) == 0 || slices.Contains(i.Capabilities, "completion")
}

// Show is POST /api/show.
func (o Ollama) Show(ctx context.Context, model string) (Info, error) {
	var v struct {
		Capabilities []string       `json:"capabilities"`
		ModelInfo    map[string]any `json:"model_info"`
		Details      struct {
			Runner string `json:"runner"`
		} `json:"details"`
	}
	if err := o.call(ctx, http.MethodPost, "/api/show", map[string]any{"model": model}, &v); err != nil {
		return Info{}, err
	}
	info := parseModelInfo(v.ModelInfo)
	info.Capabilities = v.Capabilities
	info.Runner = v.Details.Runner
	return info, nil
}

// parseModelInfo reads a model's GGUF metadata, whose keys carry its
// architecture's name: qwen35.block_count and so on. head_count_kv is one
// number, or one per layer, 0 for a layer without a cache; a model whose
// layers alternate with ones that keep no cache says how often a full
// attention layer comes.
func parseModelInfo(mi map[string]any) Info {
	arch, _ := mi["general.architecture"].(string)
	num := func(key string) (float64, bool) {
		v, ok := mi[arch+"."+key].(float64)
		return v, ok
	}
	n := func(key string) int { v, _ := num(key); return int(v) }
	var info Info
	info.Context = n("context_length")
	layers := n("block_count")
	heads := n("attention.head_count")
	info.KeyLen, info.ValueLen = n("attention.key_length"), n("attention.value_length")
	if info.KeyLen == 0 && heads > 0 {
		info.KeyLen = n("embedding_length") / heads
	}
	if info.ValueLen == 0 {
		info.ValueLen = info.KeyLen
	}
	if pattern, ok := mi[arch+".layer_pattern"].(string); ok && len(pattern) == layers {
		layerPattern(&info, mi, arch, pattern, heads)
		return info
	}
	switch kv := mi[arch+".attention.head_count_kv"].(type) {
	case []any:
		for _, h := range kv {
			if f, ok := h.(float64); ok && f > 0 {
				info.KVHeads = append(info.KVHeads, int(f))
			}
		}
	case float64:
		every := max(n("full_attention_interval"), 1)
		for i := range layers {
			if (i+1)%every == 0 {
				info.KVHeads = append(info.KVHeads, int(kv))
			}
		}
	default:
		// No K/V head count: every layer keeps a cache, one per head.
		for range layers {
			info.KVHeads = append(info.KVHeads, heads)
		}
	}
	return info
}

// layerPattern fills in the cache shape of a model whose metadata spells
// out each layer's kind, as NVIDIA's Dory does: '*' attends to the whole
// context, 'S' to a sliding window of attention.sliding_window tokens and
// '-' keeps no cache. A looped model runs its recurrent layers num_loops
// times. With recurrent_kv_cache_mode per_loop, each pass keeps a cache of
// its own; with last_loop, the passes share one.
func layerPattern(info *Info, mi map[string]any, arch, pattern string, heads int) {
	n := func(key string) int { v, _ := mi[arch+"."+key].(float64); return int(v) }
	headsAt := func(i int) int {
		switch kv := mi[arch+".attention.head_count_kv"].(type) {
		case []any:
			if i < len(kv) {
				f, _ := kv[i].(float64)
				return int(f)
			}
			return 0
		case float64:
			return int(kv)
		}
		return heads
	}
	in, rec := n("input_layer_count"), n("recurrent_layer_count")
	loops := 1
	if mode, _ := mi[arch+".recurrent_kv_cache_mode"].(string); mode != "last_loop" && rec > 0 && in+rec <= len(pattern) {
		loops = max(n("num_loops"), 1)
	}
	info.Window = n("attention.sliding_window")
	for i, kind := range pattern {
		h := headsAt(i)
		if kind == '-' || h <= 0 {
			continue
		}
		copies := 1
		if i >= in && i < in+rec {
			copies = loops
		}
		for range copies {
			if kind == 'S' && info.Window > 0 {
				info.SWAHeads = append(info.SWAHeads, h)
			} else {
				info.KVHeads = append(info.KVHeads, h)
			}
		}
	}
}

// Loaded is a model in memory, from GET /api/ps.
type Loaded struct {
	Name    string
	Size    int64 // what it takes in memory, its context cache included
	VRAM    int64 // the part in GPU memory
	Context int   // the context it was loaded with
}

// Running is GET /api/ps.
func (o Ollama) Running(ctx context.Context) ([]Loaded, error) {
	var v struct {
		Models []struct {
			Name          string `json:"name"`
			Model         string `json:"model"`
			Size          int64  `json:"size"`
			SizeVRAM      int64  `json:"size_vram"`
			ContextLength int    `json:"context_length"`
		} `json:"models"`
	}
	if err := o.call(ctx, http.MethodGet, "/api/ps", nil, &v); err != nil {
		return nil, err
	}
	out := make([]Loaded, 0, len(v.Models))
	for _, m := range v.Models {
		name := m.Name
		if name == "" {
			name = m.Model
		}
		out = append(out, Loaded{Name: name, Size: m.Size, VRAM: m.SizeVRAM, Context: m.ContextLength})
	}
	return out, nil
}

// Load loads a model the way Claude Code will, with a one-token request to
// the Anthropic API Ollama serves (POST /v1/messages), so it gets the same
// context an agent gets.
func (o Ollama) Load(ctx context.Context, model string) error {
	return o.call(ctx, http.MethodPost, "/v1/messages", map[string]any{
		"model":      model,
		"max_tokens": 1,
		"messages":   []map[string]any{{"role": "user", "content": "Reply with OK."}},
	}, nil)
}

// Use is one answered call to a model, as a meter sees it (WithMeter).
type Use struct {
	Model  string
	URL    string        // the server it went to
	Prompt int64         // the tokens it read (prompt_eval_count)
	Output int64         // the tokens it wrote (eval_count)
	Took   time.Duration // from the request to the answer's end
}

type meterKey struct{}

// WithMeter returns a copy of ctx under which each call to a model, Embed
// or Chat, reports to meter once it is answered, as net/http/httptrace's
// hooks ride a request's context. Irie's ledger counts its own calls this
// way (DESIGN §6.3). A call that fails reports nothing.
func WithMeter(ctx context.Context, meter func(Use)) context.Context {
	return context.WithValue(ctx, meterKey{}, meter)
}

// report tells ctx's meter, if it has one, of a call.
func (o Ollama) report(ctx context.Context, model string, start time.Time, prompt, output int64) {
	if m, ok := ctx.Value(meterKey{}).(func(Use)); ok && m != nil {
		m(Use{Model: model, URL: o.URL, Prompt: prompt, Output: output, Took: time.Since(start)})
	}
}

// Embed is POST /api/embed: an embedding of each input, in order, by an
// embedding model. keep is how long the server keeps the model loaded
// afterwards (keep_alive, such as "30m"); "" is the server's default.
func (o Ollama) Embed(ctx context.Context, model string, inputs []string, keep string) ([][]float64, error) {
	body := map[string]any{"model": model, "input": inputs}
	if keep != "" {
		body["keep_alive"] = keep
	}
	var v struct {
		Embeddings [][]float64 `json:"embeddings"`
		Prompt     int64       `json:"prompt_eval_count"`
	}
	start := time.Now()
	if err := o.call(ctx, http.MethodPost, "/api/embed", body, &v); err != nil {
		return nil, err
	}
	if len(v.Embeddings) != len(inputs) {
		return nil, fmt.Errorf("ollama: %d embeddings for %d inputs", len(v.Embeddings), len(inputs))
	}
	o.report(ctx, model, start, v.Prompt, 0)
	return v.Embeddings, nil
}

// ChatMessage is one message of a chat: its role, system, user or
// assistant, and its words.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatOptions tune a chat.
type ChatOptions struct {
	// Think, when set, turns a thinking model's thinking on or off; nil
	// leaves the model's own way, and a model that doesn't think must
	// get nil.
	Think       *bool
	Temperature float64
	Context     int    // its context in tokens (num_ctx); 0 = the server's
	Keep        string // how long the server keeps the model loaded afterwards (keep_alive); "" = its default
	// JSON asks for a reply that is one well-formed JSON object (format
	// "json"); the messages must ask for JSON too, as Ollama's docs say.
	JSON bool
	// Schema, when set, holds the reply to this JSON schema (format: the
	// schema, Ollama's structured outputs): the server decodes only what
	// it allows, so a small model cannot leave out a field it requires.
	// It goes in place of JSON.
	Schema json.RawMessage
}

// Chat is POST /api/chat, streamed: part, when set, gets each piece of the
// reply as it comes, and Chat returns the whole of it.
func (o Ollama) Chat(ctx context.Context, model string, msgs []ChatMessage, opt ChatOptions, part func(string)) (string, error) {
	body := map[string]any{"model": model, "messages": msgs, "stream": true}
	options := map[string]any{"temperature": opt.Temperature}
	if opt.Context > 0 {
		options["num_ctx"] = opt.Context
	}
	body["options"] = options
	if opt.Think != nil {
		body["think"] = *opt.Think
	}
	if opt.Keep != "" {
		body["keep_alive"] = opt.Keep
	}
	switch {
	case len(opt.Schema) > 0:
		body["format"] = opt.Schema
	case opt.JSON:
		body["format"] = "json"
	}
	start := time.Now()
	resp, err := o.do(ctx, http.MethodPost, "/api/chat", body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out strings.Builder
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		var v struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Done   bool   `json:"done"`
			Error  string `json:"error"`
			Prompt int64  `json:"prompt_eval_count"`
			Output int64  `json:"eval_count"`
		}
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			continue
		}
		if v.Error != "" {
			return out.String(), &APIError{Status: http.StatusOK, Msg: v.Error}
		}
		if v.Message.Content != "" {
			out.WriteString(v.Message.Content)
			if part != nil {
				part(v.Message.Content)
			}
		}
		if v.Done {
			o.report(ctx, model, start, v.Prompt, v.Output)
			return out.String(), nil
		}
	}
	if err := sc.Err(); err != nil {
		return out.String(), err
	}
	if err := ctx.Err(); err != nil {
		return out.String(), err
	}
	// The stream ended without its last word.
	return out.String(), io.ErrUnexpectedEOF
}

// Unload lets a loaded model go at once, freeing the memory it holds
// (POST /api/generate with keep_alive 0, as Ollama's API documents).
func (o Ollama) Unload(ctx context.Context, model string) error {
	return o.call(ctx, http.MethodPost, "/api/generate", map[string]any{"model": model, "keep_alive": 0}, nil)
}

// Progress is one status line of a pull.
type Progress struct {
	Status    string `json:"status"`
	Digest    string `json:"digest"`
	Total     int64  `json:"total"`
	Completed int64  `json:"completed"`
}

// Pull is POST /api/pull. It calls progress for each status Ollama streams.
func (o Ollama) Pull(ctx context.Context, model string, progress func(Progress)) error {
	resp, err := o.do(ctx, http.MethodPost, "/api/pull", map[string]any{"model": model, "stream": true})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var p struct {
			Progress
			Error string `json:"error"`
		}
		if err := json.Unmarshal(sc.Bytes(), &p); err != nil {
			continue
		}
		if p.Error != "" {
			return &APIError{Status: http.StatusOK, Msg: p.Error}
		}
		if progress != nil {
			progress(p.Progress)
		}
		if p.Status == "success" {
			return nil
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return errors.New("ollama: the pull ended without success")
}
