// Package external is the runtime of agents that run outside the registry: it starts nothing and only
// publishes the addresses where a deployed agent answers.
package external

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
	"github.com/agentregistry-dev/agentregistry/pkg/types"
)

// RuntimeType is the value of a Runtime's spec.type that selects this adapter.
const RuntimeType = "External"

// Same registration as the registry's built-in runtimes: a Runtime of an unknown type is refused when applied.
func init() {
	v1alpha1.KnownRuntimeTypes[RuntimeType] = struct{}{}
}

// Adapter turns Deployment.spec.runtimeConfig.host and the Agent's endpoints into status.runtime.endpoints.
type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Type() string { return RuntimeType }

func (a *Adapter) SupportedTargetKinds() []string { return []string{v1alpha1.KindAgent} }

func (a *Adapter) Apply(_ context.Context, in types.ApplyInput) (*types.ApplyResult, error) {
	agent, ok := in.Target.(*v1alpha1.Agent)
	if !ok {
		return nil, fmt.Errorf("external runtime: target is a %T, only agents are supported", in.Target)
	}
	host, err := hostOf(in.Deployment)
	if err != nil {
		return notReady("MissingHost", err.Error()), nil
	}
	endpoints := endpointsOf(agent, host)
	if len(endpoints) == 0 {
		return notReady("NoEndpoint", "the agent declares no endpoint with a port"), nil
	}
	return &types.ApplyResult{
		Conditions: []v1alpha1.Condition{condition("Ready", v1alpha1.ConditionTrue, "External", "the agent runs outside the registry")},
		Runtime:    &v1alpha1.DeploymentRuntimeStatus{Endpoint: endpoints[0].URL, Endpoints: endpoints},
	}, nil
}

func (a *Adapter) Remove(_ context.Context, _ types.RemoveInput) (*types.RemoveResult, error) {
	return &types.RemoveResult{
		Conditions: []v1alpha1.Condition{condition("Ready", v1alpha1.ConditionFalse, "Removed", "the agent is no longer offered")},
	}, nil
}

// Logs has nothing to stream: the agent's logs stay where it runs.
func (a *Adapter) Logs(_ context.Context, _ types.LogsInput) (<-chan types.LogLine, error) {
	lines := make(chan types.LogLine)
	close(lines)
	return lines, nil
}

func hostOf(deployment *types.DeploymentRecord) (string, error) {
	if deployment == nil || deployment.Deployment == nil {
		return "", fmt.Errorf("no deployment")
	}
	host, _ := deployment.Spec.RuntimeConfig["host"].(string)
	if strings.TrimSpace(host) == "" {
		return "", fmt.Errorf("spec.runtimeConfig.host is required by the External runtime")
	}
	return host, nil
}

// An endpoint without a port is skipped: outside the registry there is no default agent port to fall back on.
func endpointsOf(agent *v1alpha1.Agent, host string) []v1alpha1.DeploymentEndpoint {
	if agent.Spec.Source == nil {
		return nil
	}
	var endpoints []v1alpha1.DeploymentEndpoint
	for _, endpoint := range agent.Spec.Source.Endpoints {
		if endpoint.Port == 0 {
			continue
		}
		path := endpoint.Path
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		endpoints = append(endpoints, v1alpha1.DeploymentEndpoint{
			Protocol: endpoint.Protocol,
			URL:      fmt.Sprintf("http://%s:%d%s", host, endpoint.Port, path),
		})
	}
	return endpoints
}

func notReady(reason, message string) *types.ApplyResult {
	return &types.ApplyResult{Conditions: []v1alpha1.Condition{condition("Ready", v1alpha1.ConditionFalse, reason, message)}}
}

func condition(kind string, status v1alpha1.ConditionStatus, reason, message string) v1alpha1.Condition {
	return v1alpha1.Condition{Type: kind, Status: status, Reason: reason, Message: message, LastTransitionTime: time.Now().UTC()}
}

var _ types.DeploymentAdapter = (*Adapter)(nil)
