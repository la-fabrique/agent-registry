//go:build integration

// Package integration checks the running registry through its HTTP API, with real Keycloak tokens: the rules that only
// hold once agentregistry, our hooks, PostgreSQL and Keycloak work together.
package integration

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

// Users and clients of packages/iam-keycloak/realm-agents.json.
const (
	publisherClient = "agent-publisher"
	publisherSecret = "agent-publisher-dev-secret"
	personClient    = "company-tools-cli"
	registryScope   = "agent-registry"
)

func registryURL() string { return env("AGENT_REGISTRY_URL", "http://localhost:12122") }

func tokenURL() string {
	return env("KEYCLOAK_TOKEN_URL", "http://localhost:8180/realms/agents/protocol/openid-connect/token")
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// unique keeps the names of one run apart from those of earlier runs on the same stack.
func unique(name string) string {
	suffix := make([]byte, 4)
	_, _ = rand.Read(suffix)
	return name + "-" + hex.EncodeToString(suffix)
}

// caller is whoever presents a token to the registry; an empty token means a call without one.
type caller struct {
	t     *testing.T
	token string
}

func publisher(t *testing.T) caller {
	return caller{t, token(t, url.Values{
		"grant_type": {"client_credentials"}, "client_id": {publisherClient}, "client_secret": {publisherSecret},
		"scope": {registryScope},
	})}
}

// person signs in with the password grant; the realm's passwords are the user names.
func person(t *testing.T, username string) caller {
	return caller{t, personToken(t, username, registryScope)}
}

func personToken(t *testing.T, username, scope string) string {
	return token(t, url.Values{
		"grant_type": {"password"}, "client_id": {personClient}, "username": {username}, "password": {username},
		"scope": {scope},
	})
}

func token(t *testing.T, form url.Values) string {
	t.Helper()
	response, err := http.PostForm(tokenURL(), form)
	if err != nil {
		t.Fatalf("get a token: %v", err)
	}
	defer response.Body.Close()
	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil || body.AccessToken == "" {
		t.Fatalf("get a token: status %d, %v", response.StatusCode, err)
	}
	return body.AccessToken
}

func (c caller) do(method, path, contentType, body string) (int, []byte) {
	c.t.Helper()
	request, err := http.NewRequest(method, registryURL()+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return response.StatusCode, data
}

func (c caller) get(path string) (int, []byte) { return c.do(http.MethodGet, path, "", "") }

func (c caller) delete(path string) int {
	status, _ := c.do(http.MethodDelete, path, "", "")
	return status
}

type applyResult struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Error  string `json:"error"`
}

// apply sends one document: a body of several documents applies only the first one. The registry answers 200 even
// when it refuses the document; the refusal is in the result.
func (c caller) apply(document string) applyResult {
	c.t.Helper()
	status, data := c.do(http.MethodPost, "/v0/apply", "application/yaml", document)
	var body struct {
		Results []applyResult `json:"results"`
	}
	if err := json.Unmarshal(data, &body); err != nil || len(body.Results) != 1 {
		c.t.Fatalf("apply: status %d, body %s", status, data)
	}
	return body.Results[0]
}

func (c caller) mustApply(document string) {
	c.t.Helper()
	if result := c.apply(document); result.Status == "failed" {
		c.t.Fatalf("apply %s %s refused: %s", result.Kind, result.Name, result.Error)
	}
}

func (c caller) mustRefuse(document, reason string) {
	c.t.Helper()
	result := c.apply(document)
	if result.Status != "failed" {
		c.t.Fatalf("apply %s %s accepted (%s), expected a refusal", result.Kind, result.Name, result.Status)
	}
	if !strings.Contains(result.Error, reason) {
		c.t.Fatalf("apply %s %s refused for %q, expected %q", result.Kind, result.Name, result.Error, reason)
	}
}

// names lists the names a caller sees on a list route, every page of it: the stack keeps what earlier runs applied.
func (c caller) names(path string) []string {
	c.t.Helper()
	var names []string
	cursor := ""
	for {
		page := path
		if cursor != "" {
			page += "?cursor=" + url.QueryEscape(cursor)
		}
		status, data := c.get(page)
		if status != http.StatusOK {
			c.t.Fatalf("GET %s: status %d, body %s", page, status, data)
		}
		var body struct {
			Items []struct {
				Metadata struct {
					Name string `json:"name"`
				} `json:"metadata"`
			} `json:"items"`
			NextCursor string `json:"nextCursor"`
		}
		if err := json.Unmarshal(data, &body); err != nil {
			c.t.Fatal(err)
		}
		for _, item := range body.Items {
			names = append(names, item.Metadata.Name)
		}
		if body.NextCursor == "" {
			return names
		}
		cursor = body.NextCursor
	}
}

// eventually retries a check the registry settles asynchronously, such as a deployment's status.
func eventually(t *testing.T, check func() error) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		err := check()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
