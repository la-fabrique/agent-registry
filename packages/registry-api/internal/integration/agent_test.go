//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

type deploymentStatus struct {
	Status struct {
		Conditions []struct {
			Type   string `json:"type"`
			Status string `json:"status"`
			Reason string `json:"reason"`
		} `json:"conditions"`
		Runtime struct {
			Endpoints []struct {
				Protocol string `json:"protocol"`
				URL      string `json:"url"`
			} `json:"endpoints"`
		} `json:"runtime"`
	} `json:"status"`
}

func (c caller) deployment(name string) (deploymentStatus, error) {
	var deployment deploymentStatus
	status, data := c.get("/v0/deployments/" + name)
	if status != http.StatusOK {
		return deployment, fmt.Errorf("GET deployment %s: status %d", name, status)
	}
	return deployment, json.Unmarshal(data, &deployment)
}

func (d deploymentStatus) ready() (status, reason string) {
	for _, condition := range d.Status.Conditions {
		if condition.Type == "Ready" {
			return condition.Status, condition.Reason
		}
	}
	return "", ""
}

func TestTheExternalRuntimeRunsNothingAndPublishesTheAddressItIsGiven(t *testing.T) {
	publisher := publisher(t)
	runtime := unique("external")
	name := unique("leave")
	publisher.mustApply(runtimeDocument(runtime))
	publisher.mustApply(agentDocument(name, map[string]string{"auth": "static"}))
	publisher.mustApply(deploymentDocument(name, runtime, "leave-agent"))

	eventually(t, func() error {
		deployment, err := publisher.deployment(name)
		if err != nil {
			return err
		}
		if status, reason := deployment.ready(); status != "True" {
			return fmt.Errorf("deployment not ready: %s %s", status, reason)
		}
		endpoints := deployment.Status.Runtime.Endpoints
		if len(endpoints) != 1 || endpoints[0].Protocol != "AGUI" || endpoints[0].URL != "http://leave-agent:8084/ag-ui" {
			return fmt.Errorf("endpoints %+v, expected AGUI http://leave-agent:8084/ag-ui", endpoints)
		}
		return nil
	})
}

func TestADeploymentWithoutAHostIsNotReady(t *testing.T) {
	publisher := publisher(t)
	runtime := unique("external")
	name := unique("homeless")
	publisher.mustApply(runtimeDocument(runtime))
	publisher.mustApply(agentDocument(name, nil))
	publisher.mustApply(deploymentDocument(name, runtime, ""))

	eventually(t, func() error {
		deployment, err := publisher.deployment(name)
		if err != nil {
			return err
		}
		if status, reason := deployment.ready(); status != "False" || reason != "MissingHost" {
			return fmt.Errorf("Ready %s %s, expected False MissingHost", status, reason)
		}
		return nil
	})
}

func TestAnAgentDeclaredWrongIsRefused(t *testing.T) {
	cases := []struct {
		name        string
		annotations map[string]string
		reason      string
	}{
		{"an unknown authentication mode", map[string]string{"auth": "basic"}, "must be oidc or static"},
		{"oidc without an audience", map[string]string{"auth": "oidc"}, "requires la-fabrique.github.io/audience"},
		{"an audience without oidc", map[string]string{"auth": "static", "audience": "leave"}, "only allowed with"},
		{"the former annotation prefix", map[string]string{"ai-build.dev/auth": "static"}, "is no longer read"},
		{"an empty opening message", map[string]string{"opening-message": " "}, "must not be empty"},
		{"groups naming no group", map[string]string{"groups": " , "}, "must name at least one group"},
		{"roles naming no role", map[string]string{"roles": ","}, "must name at least one role"},
	}
	publisher := publisher(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			publisher.mustRefuse(agentDocument(unique("wrong"), c.annotations), c.reason)
		})
	}
}

func TestAnAgentDeclaredRightIsAccepted(t *testing.T) {
	publisher := publisher(t)
	publisher.mustApply(agentDocument(unique("oidc"), map[string]string{"auth": "oidc", "audience": "leave"}))
	publisher.mustApply(agentDocument(unique("greets"), map[string]string{"opening-message": "Greet the user."}))
	publisher.mustApply(agentDocument(unique("teams"), map[string]string{"groups": " human-resources , sales "}))
}
