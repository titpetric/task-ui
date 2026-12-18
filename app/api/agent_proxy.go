package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/agentcfg"
	"github.com/titpetric/task-ui/storage"
)

// proxyBodyLimit bounds the JSON request a harness sends through task-ui.
const proxyBodyLimit = 16 << 20

// agentEndpoint resolves the configured endpoint and remote key for the request's user.
func (h *Handlers) agentEndpoint(r *http.Request) (*agentcfg.Endpoint, string, error) {
	user := access.UserFrom(r.Context())
	if user == nil {
		return nil, "", errors.New("sign in with an agent token")
	}
	if h.opts.Agents == nil {
		return nil, "", errors.New("agent profiles aren't available on this instance")
	}
	_, endpoint, err := h.opts.Agents.Effective(r.Context(), user.ID)
	if err != nil {
		return nil, "", err
	}
	if endpoint == nil || endpoint.Provider == "" || endpoint.Model == "" {
		return nil, "", errors.New("this user has no model endpoint and model configured")
	}
	var key *model.Secret
	if endpoint.ResourceID != "" {
		key, err = h.modelResourceKey(r.Context(), endpoint.ResourceID)
	} else {
		key, err = h.agentKey(r.Context(), user.ID)
	}
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return nil, "", err
	}
	content := ""
	if key != nil {
		content = key.Content
	}
	return endpoint, content, nil
}

// agentAnthropicProxy proxies the configured endpoint in Anthropic's message API.
func (h *Handlers) agentAnthropicProxy(w http.ResponseWriter, r *http.Request) {
	h.agentProxy(w, r, "anthropic")
}

// agentOpenAIProxy proxies the configured endpoint in the OpenAI-compatible API.
func (h *Handlers) agentOpenAIProxy(w http.ResponseWriter, r *http.Request) {
	h.agentProxy(w, r, "openai")
}

// agentProxy authenticates an agent token, enforces the configured model and forwards with the real key.
func (h *Handlers) agentProxy(w http.ResponseWriter, r *http.Request, kind string) {
	endpoint, key, err := h.agentEndpoint(r)
	if err != nil {
		writeProxyError(w, http.StatusConflict, err.Error())
		return
	}
	prefix := "/agent/" + kind
	rest := strings.TrimPrefix(r.URL.Path, prefix)
	if rest == "" {
		rest = "/"
	}
	if r.Method == http.MethodGet && strings.HasSuffix(strings.TrimRight(rest, "/"), "/models") {
		writeJSON(w, http.StatusOK, allowedModels(endpoint.Model, kind))
		return
	}
	if r.Method != http.MethodPost {
		writeProxyError(w, http.StatusMethodNotAllowed, "only POST and GET /models are proxied")
		return
	}
	if !allowedProxyPath(rest) {
		writeProxyError(w, http.StatusNotFound, "this endpoint is not proxied")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, proxyBodyLimit+1))
	if err != nil {
		writeProxyError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(body) > proxyBodyLimit {
		writeProxyError(w, http.StatusRequestEntityTooLarge, "request body is too large")
		return
	}
	var payload map[string]json.RawMessage
	if len(strings.TrimSpace(string(body))) == 0 {
		payload = map[string]json.RawMessage{}
	} else if err := json.Unmarshal(body, &payload); err != nil {
		writeProxyError(w, http.StatusBadRequest, "request body must be JSON")
		return
	}
	if raw, ok := payload["model"]; ok {
		var requested string
		if err := json.Unmarshal(raw, &requested); err == nil && strings.TrimSpace(requested) != "" && requested != endpoint.Model {
			writeProxyError(w, http.StatusForbidden, fmt.Sprintf("model %q is not allowed; this agent is configured for %q", requested, endpoint.Model))
			return
		}
	}
	payload["model"], _ = json.Marshal(endpoint.Model)
	body, err = json.Marshal(payload)
	if err != nil {
		writeProxyError(w, http.StatusInternalServerError, err.Error())
		return
	}
	target, err := proxyTarget(kind, endpoint.Provider, endpoint.BaseURL, rest)
	if err != nil {
		writeProxyError(w, http.StatusBadRequest, err.Error())
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target, strings.NewReader(string(body)))
	if err != nil {
		writeProxyError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Header = r.Header.Clone()
	for _, name := range []string{"Authorization", "X-Api-Key", "Api-Key", "Host", "Content-Length"} {
		req.Header.Del(name)
	}
	req.Header.Set("Content-Type", "application/json")
	if endpoint.Provider == agentcfg.ProviderAnthropic {
		if key != "" {
			req.Header.Set("x-api-key", key)
		}
		if req.Header.Get("anthropic-version") == "" {
			req.Header.Set("anthropic-version", "2023-06-01")
		}
	} else if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	} else if endpoint.Provider == agentcfg.ProviderOpenAI || endpoint.Provider == agentcfg.ProviderOpenAPI {
		req.Header.Set("Authorization", "Bearer local")
	}
	resp, err := (&http.Client{Timeout: 10 * time.Minute}).Do(req)
	if err != nil {
		writeProxyError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer resp.Body.Close()
	for name, values := range resp.Header {
		if hopHeader(name) {
			continue
		}
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32<<10)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			_, _ = w.Write(buf[:n])
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err != nil {
			break
		}
	}
}

// proxyTarget resolves the upstream URL for the configured provider and request path.
func proxyTarget(kind, provider, base, rest string) (string, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	switch provider {
	case agentcfg.ProviderAnthropic:
		if base == "" {
			base = "https://api.anthropic.com"
		}
	case agentcfg.ProviderOpenRouter:
		if base == "" {
			if kind == "anthropic" {
				base = "https://openrouter.ai/api"
			} else {
				base = "https://openrouter.ai/api/v1"
			}
		} else if kind == "openai" && strings.HasSuffix(base, "/api") {
			base += "/v1"
		}
	case agentcfg.ProviderOpenAI, agentcfg.ProviderOpenAPI:
		if base == "" {
			return "", fmt.Errorf("%s needs a base URL", provider)
		}
	default:
		return "", fmt.Errorf("provider %q", provider)
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", errors.New("the base URL needs a scheme and a host")
	}
	path := "/" + strings.TrimLeft(rest, "/")
	if strings.HasSuffix(parsed.Path, "/v1") && strings.HasPrefix(path, "/v1/") {
		path = strings.TrimPrefix(path, "/v1")
	}
	return base + path, nil
}

// allowedProxyPath limits the proxy to model inference routes.
func allowedProxyPath(path string) bool {
	path = strings.TrimRight(path, "/")
	for _, suffix := range []string{"/v1/messages", "/v1/messages/count_tokens", "/v1/chat/completions", "/v1/responses"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

// allowedModels answers a harness model-list request with only the configured model.
func allowedModels(modelID, kind string) map[string]any {
	if kind == "anthropic" {
		return map[string]any{"data": []map[string]any{{
			"id": modelID, "type": "model", "display_name": modelID,
		}}, "has_more": false}
	}
	return map[string]any{"object": "list", "data": []map[string]any{{
		"id": modelID, "object": "model", "owned_by": "task-ui",
	}}}
}

// hopHeader reports headers that belong to one connection and not the response.
func hopHeader(name string) bool {
	switch strings.ToLower(name) {
	case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization", "te", "trailer", "transfer-encoding", "upgrade", "content-length":
		return true
	}
	return false
}

// writeProxyError writes the error shape harness clients understand.
func writeProxyError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]any{
		"message": message, "type": "invalid_request_error", "code": status,
	}})
}
