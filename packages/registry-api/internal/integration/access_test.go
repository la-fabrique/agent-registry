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
	deployer := deployer(t)
	forHR := unique("leave")
	forEveryone := unique("welcome")
	forBetaTesters := unique("leave-v2")
	deployer.mustApply(agentDocument(forHR, map[string]string{"groups": "human-resources"}))
	deployer.mustApply(agentDocument(forEveryone, nil))
	deployer.mustApply(agentDocument(forBetaTesters, map[string]string{"roles": "beta-tester-example-visibility"}))

	cases := []struct {
		who          string
		sees, misses []string
	}{
		{"marie", []string{forHR, forEveryone}, []string{forBetaTesters}},
		{"julie", []string{forEveryone, forBetaTesters}, []string{forHR}},
		{"paul", []string{forHR, forEveryone, forBetaTesters}, nil},
		// A resource admin is also a resource editor: the groups and roles hide nothing from Jean.
		{"jean", []string{forHR, forEveryone, forBetaTesters}, nil},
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
	t.Run("a deployer sees every agent", func(t *testing.T) {
		listed := deployer.names("/v0/agents")
		for _, name := range []string{forHR, forEveryone, forBetaTesters} {
			if !slices.Contains(listed, name) {
				t.Errorf("the deployer does not list %s", name)
			}
		}
	})
}

func TestADeploymentIsListedOnlyToThoseWhoSeeItsAgent(t *testing.T) {
	deployer := deployer(t)
	runtime := unique("external")
	name := unique("payroll")
	deployer.mustApply(runtimeDocument(runtime))
	deployer.mustApply(agentDocument(name, map[string]string{"groups": "payroll-managers"}))
	deployer.mustApply(deploymentDocument(name, runtime, name))

	if listed := person(t, "marie").names("/v0/deployments"); slices.Contains(listed, name) {
		t.Errorf("marie lists the deployment of an agent meant for payroll-managers")
	}
	if status, _ := person(t, "marie").get("/v0/deployments/" + name); status != http.StatusNotFound {
		t.Errorf("marie reads the deployment with status %d, expected 404", status)
	}
	if listed := deployer.names("/v0/deployments"); !slices.Contains(listed, name) {
		t.Errorf("the deployer does not list the deployment")
	}
}

func TestRepublishingAnAgentReplacesItsGroups(t *testing.T) {
	deployer := deployer(t)
	name := unique("expenses")
	deployer.mustApply(agentDocument(name, map[string]string{"groups": "human-resources"}))
	deployer.mustApply(agentDocument(name, map[string]string{"groups": "sales"}))

	if slices.Contains(person(t, "marie").names("/v0/agents"), name) {
		t.Error("marie still lists the agent once it is meant for sales only")
	}
	if !slices.Contains(person(t, "julie").names("/v0/agents"), name) {
		t.Error("julie does not list the agent now meant for sales")
	}
}

func TestOnlyAResourceEditorChangesTheAgents(t *testing.T) {
	name := unique("intruder")
	for _, who := range []string{"marie", "paul"} {
		t.Run(who, func(t *testing.T) {
			person(t, who).mustRefuse(agentDocument(name, nil), "only a resource editor changes the agent registry")
		})
	}
	person(t, "jean").mustApply(agentDocument(unique("jean-agent"), nil))
	deployer := deployer(t)
	deployer.mustApply(agentDocument(name, nil))
	if status := person(t, "paul").delete("/v0/agents/" + name + "/latest"); status != http.StatusForbidden {
		t.Errorf("paul deletes an agent with status %d, expected 403", status)
	}
	if status := deployer.delete("/v0/agents/" + name + "/latest"); status != http.StatusNoContent {
		t.Errorf("the deployer deletes an agent with status %d, expected 204", status)
	}
}

func TestOnlyAResourceAdminReadsTheSecrets(t *testing.T) {
	if status, _ := deployer(t).get("/v0/secrets"); status != http.StatusForbidden {
		t.Errorf("the deployer, a resource editor, lists the secrets with status %d, expected 403", status)
	}
	if status, _ := person(t, "jean").get("/v0/secrets"); status != http.StatusOK {
		t.Errorf("jean, a resource admin, lists the secrets with status %d, expected 200", status)
	}
}
