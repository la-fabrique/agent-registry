package external

import (
	"context"
	"testing"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
	"github.com/agentregistry-dev/agentregistry/pkg/types"
)

func agentServing(endpoints ...v1alpha1.AgentEndpoint) *v1alpha1.Agent {
	return &v1alpha1.Agent{Spec: v1alpha1.AgentSpec{Source: &v1alpha1.AgentSource{Endpoints: endpoints}}}
}

func deploymentOn(runtimeConfig map[string]any) *types.DeploymentRecord {
	return &types.DeploymentRecord{Deployment: &v1alpha1.Deployment{Spec: v1alpha1.DeploymentSpec{RuntimeConfig: runtimeConfig}}}
}

func apply(t *testing.T, agent *v1alpha1.Agent, deployment *types.DeploymentRecord) *types.ApplyResult {
	t.Helper()
	result, err := New().Apply(context.Background(), types.ApplyInput{Target: agent, Deployment: deployment})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return result
}

func TestPublishesEachEndpointOnTheDeploymentHost(t *testing.T) {
	agent := agentServing(
		v1alpha1.AgentEndpoint{Protocol: v1alpha1.AgentProtocolAGUI, Port: 8084, Path: "/ag-ui"},
		v1alpha1.AgentEndpoint{Protocol: v1alpha1.AgentProtocolA2A, Port: 9000},
	)
	result := apply(t, agent, deploymentOn(map[string]any{"host": "leave-agent"}))

	if got := result.Conditions[0]; got.Type != "Ready" || got.Status != v1alpha1.ConditionTrue {
		t.Fatalf("condition = %+v, want Ready=True", got)
	}
	want := []v1alpha1.DeploymentEndpoint{
		{Protocol: v1alpha1.AgentProtocolAGUI, URL: "http://leave-agent:8084/ag-ui"},
		{Protocol: v1alpha1.AgentProtocolA2A, URL: "http://leave-agent:9000/"},
	}
	if len(result.Runtime.Endpoints) != len(want) {
		t.Fatalf("endpoints = %+v, want %+v", result.Runtime.Endpoints, want)
	}
	for i := range want {
		if result.Runtime.Endpoints[i] != want[i] {
			t.Errorf("endpoint %d = %+v, want %+v", i, result.Runtime.Endpoints[i], want[i])
		}
	}
	if result.Runtime.Endpoint != want[0].URL {
		t.Errorf("primary endpoint = %q, want %q", result.Runtime.Endpoint, want[0].URL)
	}
}

func TestIsNotReadyWithoutHost(t *testing.T) {
	agent := agentServing(v1alpha1.AgentEndpoint{Protocol: v1alpha1.AgentProtocolAGUI, Port: 8084})
	result := apply(t, agent, deploymentOn(nil))

	if got := result.Conditions[0]; got.Status != v1alpha1.ConditionFalse || got.Reason != "MissingHost" {
		t.Fatalf("condition = %+v, want Ready=False MissingHost", got)
	}
	if result.Runtime != nil {
		t.Errorf("runtime = %+v, want none", result.Runtime)
	}
}

func TestIsNotReadyWhenNoEndpointHasAPort(t *testing.T) {
	agent := agentServing(v1alpha1.AgentEndpoint{Protocol: v1alpha1.AgentProtocolAGUI, Path: "/ag-ui"})
	result := apply(t, agent, deploymentOn(map[string]any{"host": "leave-agent"}))

	if got := result.Conditions[0]; got.Status != v1alpha1.ConditionFalse || got.Reason != "NoEndpoint" {
		t.Fatalf("condition = %+v, want Ready=False NoEndpoint", got)
	}
}

func TestRefusesATargetOtherThanAnAgent(t *testing.T) {
	_, err := New().Apply(context.Background(), types.ApplyInput{Target: &v1alpha1.MCPServer{}, Deployment: deploymentOn(nil)})
	if err == nil {
		t.Fatal("Apply accepted an MCP server")
	}
}
