//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func TestAResourceAdminPreparesAndWithdrawsACompanyTool(t *testing.T) {
	jean := person(t, "jean")
	name := unique("leave-balances")
	jean.mustApply(companyToolDocument(name, "Leave balances", "mcp", map[string]string{"groups": "human-resources"}))

	if !slices.Contains(person(t, "paul").names("/v0/companytools"), name) {
		t.Error("an agent creator does not list the prepared company tool")
	}
	if status, _ := person(t, "paul").get("/v0/companytools/" + name + "/latest"); status != http.StatusOK {
		t.Errorf("an agent creator reads the company tool with status %d", status)
	}
	if status := jean.delete("/v0/companytools/" + name + "/latest"); status != http.StatusNoContent {
		t.Fatalf("the resource admin withdraws the company tool with status %d, expected 204", status)
	}
	if slices.Contains(publisher(t).names("/v0/companytools"), name) {
		t.Error("the withdrawn company tool is still listed")
	}
}

func TestAResourceAdminChangesTheCompanyToolsOnly(t *testing.T) {
	person(t, "jean").mustRefuse(agentDocument(unique("jean-agent"), nil), "only an agent publisher changes the agent registry")
}

func TestOnlyAResourceAdminOrAPublisherChangesTheCompanyTools(t *testing.T) {
	name := unique("payroll-data")
	person(t, "paul").mustRefuse(companyToolDocument(name, "Payroll data", "mcp", nil), "only an agent publisher changes the agent registry")
	publisher(t).mustApply(companyToolDocument(name, "Payroll data", "mcp", nil))
	if status := person(t, "marie").delete("/v0/companytools/" + name + "/latest"); status != http.StatusForbidden {
		t.Errorf("marie withdraws a company tool with status %d, expected 403", status)
	}
}

func TestARequestedCompanyToolHasNoToolset(t *testing.T) {
	publisher := publisher(t)
	name := unique("expense-reports")
	publisher.mustApply(apiVersion + "kind: CompanyTool\nmetadata:\n  name: " + name + `
  labels:
    la-fabrique.github.io/tool-state: requested
  annotations:
    la-fabrique.github.io/needed-by: expenses
spec:
  description: Reads the expense reports of a team.
`)

	status, data := publisher.get("/v0/companytools/" + name + "/latest")
	if status != http.StatusOK {
		t.Fatalf("read the requested tool: status %d", status)
	}
	var tool struct {
		Metadata struct {
			Labels map[string]string `json:"labels"`
		} `json:"metadata"`
		Spec map[string]any `json:"spec"`
	}
	if err := json.Unmarshal(data, &tool); err != nil {
		t.Fatal(err)
	}
	if state := tool.Metadata.Labels["la-fabrique.github.io/tool-state"]; state != "requested" {
		t.Errorf("tool-state label %q, expected requested", state)
	}
	if _, found := tool.Spec["toolset"]; found {
		t.Errorf("the requested tool has a toolset: %v", tool.Spec)
	}
}

func TestACompanyToolTheCreatorCouldNotChooseIsRefused(t *testing.T) {
	jean := person(t, "jean")
	t.Run("a prepared tool without a title", func(t *testing.T) {
		jean.mustRefuse(companyToolDocument(unique("untitled"), "", "mcp", nil), "spec.title")
	})
	t.Run("a tool without a description", func(t *testing.T) {
		jean.mustRefuse(apiVersion+"kind: CompanyTool\nmetadata:\n  name: "+unique("blank")+"\nspec:\n  title: Blank\n", "spec.description")
	})
}
