//go:build integration

package integration

import (
	"fmt"
	"sort"
	"strings"
)

const apiVersion = "apiVersion: ar.dev/v1alpha1\n"

// annotations writes a YAML block of annotations under la-fabrique.github.io/, sorted so the documents stay stable.
func annotations(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var block strings.Builder
	block.WriteString("  annotations:\n")
	for _, key := range keys {
		name := key
		if !strings.Contains(key, "/") {
			name = "la-fabrique.github.io/" + key
		}
		fmt.Fprintf(&block, "    %s: %q\n", name, values[key])
	}
	return block.String()
}

func agentDocument(name string, annotationValues map[string]string) string {
	return apiVersion + "kind: Agent\nmetadata:\n  name: " + name + "\n" + annotations(annotationValues) + `spec:
  title: Leave assistant
  description: Answers the questions on leave.
  source:
    endpoints:
      - protocol: AGUI
        port: 8084
        path: /ag-ui
`
}

func runtimeDocument(name string) string {
	return apiVersion + "kind: Runtime\nmetadata:\n  name: " + name + "\nspec:\n  type: External\n"
}

// deploymentDocument gives the agent its address on the External runtime; an empty host leaves runtimeConfig out.
func deploymentDocument(name, runtime, host string) string {
	document := apiVersion + "kind: Deployment\nmetadata:\n  name: " + name + `
spec:
  targetRef:
    kind: Agent
    name: ` + name + `
  runtimeRef:
    kind: Runtime
    name: ` + runtime + "\n"
	if host != "" {
		document += "  runtimeConfig:\n    host: " + host + "\n"
	}
	return document
}

// companyToolDocument writes a prepared tool when toolsetType is set, a requested one otherwise.
func companyToolDocument(name, title, toolsetType string, annotationValues map[string]string) string {
	document := apiVersion + "kind: CompanyTool\nmetadata:\n  name: " + name + "\n" + annotations(annotationValues) +
		"spec:\n  description: Reads the leave balances of a team.\n"
	if title != "" {
		document += "  title: " + title + "\n"
	}
	if toolsetType != "" {
		document += "  toolset:\n    type: " + toolsetType + "\n    remote:\n      url: http://leave-balances.dev.internal/mcp\n"
	}
	return document
}
