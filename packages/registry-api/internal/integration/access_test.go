//go:build integration

package integration

import (
	"net/http"
	"slices"
	"testing"
)

func TestACallWithoutAValidTokenIsRefused(t *testing.T) {
	cases := []struct {
		name  string
		token string
	}{
		{"no token", ""},
		{"a token that is not a JWT", "not-a-token"},
		// Without the agent-registry scope, the token is not issued for the registry's audience.
		{"a token for another audience", personToken(t, "marie", "basic")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if status, _ := (caller{t, c.token}).get("/v0/agents"); status != http.StatusUnauthorized {
				t.Fatalf("status %d, expected 401", status)
			}
		})
	}
}

func TestAnAgentIsListedOnlyToTheGroupsAndRolesItIsMeantFor(t *testing.T) {
	publisher := publisher(t)
	forHR := unique("leave")
	forEveryone := unique("welcome")
	forEditors := unique("builder")
	publisher.mustApply(agentDocument(forHR, map[string]string{"groups": "human-resources"}))
	publisher.mustApply(agentDocument(forEveryone, nil))
	publisher.mustApply(agentDocument(forEditors, map[string]string{"roles": "agent-editor"}))

	cases := []struct {
		who          string
		sees, misses []string
	}{
		{"marie", []string{forHR, forEveryone}, []string{forEditors}},
		{"julie", []string{forEveryone, forEditors}, []string{forHR}},
		{"paul", []string{forHR, forEveryone, forEditors}, nil},
		{"jean", []string{forEveryone}, []string{forHR, forEditors}},
	}
	for _, c := range cases {
		t.Run(c.who, func(t *testing.T) {
			someone := person(t, c.who)
			listed := someone.names("/v0/agents")
			for _, name := range c.sees {
				if !slices.Contains(listed, name) {
					t.Errorf("%s does not list %s", c.who, name)
				}
				if status, _ := someone.get("/v0/agents/" + name); status != http.StatusOK {
					t.Errorf("%s reads %s with status %d", c.who, name, status)
				}
			}
			for _, name := range c.misses {
				if slices.Contains(listed, name) {
					t.Errorf("%s lists %s", c.who, name)
				}
				// A hidden agent is not found, rather than forbidden: its name is not disclosed either.
				if status, _ := someone.get("/v0/agents/" + name); status != http.StatusNotFound {
					t.Errorf("%s reads %s with status %d, expected 404", c.who, name, status)
				}
			}
		})
	}
	t.Run("a publisher sees every agent", func(t *testing.T) {
		listed := publisher.names("/v0/agents")
		for _, name := range []string{forHR, forEveryone, forEditors} {
			if !slices.Contains(listed, name) {
				t.Errorf("the publisher does not list %s", name)
			}
		}
	})
}

func TestADeploymentIsListedOnlyToThoseWhoSeeItsAgent(t *testing.T) {
	publisher := publisher(t)
	runtime := unique("external")
	name := unique("payroll")
	publisher.mustApply(runtimeDocument(runtime))
	publisher.mustApply(agentDocument(name, map[string]string{"groups": "payroll-managers"}))
	publisher.mustApply(deploymentDocument(name, runtime, name))

	if listed := person(t, "marie").names("/v0/deployments"); slices.Contains(listed, name) {
		t.Errorf("marie lists the deployment of an agent meant for payroll-managers")
	}
	if status, _ := person(t, "marie").get("/v0/deployments/" + name); status != http.StatusNotFound {
		t.Errorf("marie reads the deployment with status %d, expected 404", status)
	}
	if listed := publisher.names("/v0/deployments"); !slices.Contains(listed, name) {
		t.Errorf("the publisher does not list the deployment")
	}
}

func TestRepublishingAnAgentReplacesItsGroups(t *testing.T) {
	publisher := publisher(t)
	name := unique("expenses")
	publisher.mustApply(agentDocument(name, map[string]string{"groups": "human-resources"}))
	publisher.mustApply(agentDocument(name, map[string]string{"groups": "sales"}))

	if slices.Contains(person(t, "marie").names("/v0/agents"), name) {
		t.Error("marie still lists the agent once it is meant for sales only")
	}
	if !slices.Contains(person(t, "julie").names("/v0/agents"), name) {
		t.Error("julie does not list the agent now meant for sales")
	}
}

func TestOnlyAPublisherChangesTheAgents(t *testing.T) {
	name := unique("intruder")
	for _, who := range []string{"marie", "paul", "jean"} {
		t.Run(who, func(t *testing.T) {
			person(t, who).mustRefuse(agentDocument(name, nil), "only an agent publisher changes the agent registry")
		})
	}
	publisher := publisher(t)
	publisher.mustApply(agentDocument(name, nil))
	if status := person(t, "paul").delete("/v0/agents/" + name + "/latest"); status != http.StatusForbidden {
		t.Errorf("paul deletes an agent with status %d, expected 403", status)
	}
	if status := publisher.delete("/v0/agents/" + name + "/latest"); status != http.StatusNoContent {
		t.Errorf("the publisher deletes an agent with status %d, expected 204", status)
	}
}

func TestOnlyAPublisherReadsTheSecrets(t *testing.T) {
	if status, _ := person(t, "alice").get("/v0/secrets"); status != http.StatusForbidden {
		t.Errorf("a platform admin lists the secrets with status %d, expected 403", status)
	}
	if status, _ := publisher(t).get("/v0/secrets"); status != http.StatusOK {
		t.Errorf("the publisher lists the secrets with status %d, expected 200", status)
	}
}
