// Package companytool adds the CompanyTool kind: a tool the IT prepares for some teams, whose access the agent
// creator never handles. A requested tool is a CompanyTool without a toolset, until the IT prepares it.
package companytool

import (
	"encoding/json"
	"strings"

	"github.com/agentregistry-dev/agentregistry/pkg/api/v1alpha1"
)

// Kind is the name the IT and the factory apply and read company tools under.
const Kind = "CompanyTool"

// CompanyTool follows the envelope of the registry's own kinds, so /v0/apply and the generic routes serve it.
type CompanyTool struct {
	v1alpha1.TypeMeta `json:",inline" yaml:",inline"`
	Metadata          v1alpha1.ObjectMeta `json:"metadata" yaml:"metadata"`
	Spec              Spec                `json:"spec" yaml:"spec"`
	Status            v1alpha1.Status     `json:"status,omitzero" yaml:"status,omitempty"`
}

// Spec is what the creator and the assistant read, and the Docker Agent toolset the IT prepared. The toolset is
// kept as written: any toolset type is allowed, and the registry does not interpret it.
type Spec struct {
	Title       string         `json:"title,omitempty" yaml:"title,omitempty"`
	Description string         `json:"description" yaml:"description"`
	Toolset     map[string]any `json:"toolset,omitempty" yaml:"toolset,omitempty"`
}

func init() {
	v1alpha1.MustRegisterKind[*CompanyTool, Spec](Kind)
}

// Validate refuses a company tool the creator could not choose: without a description, he cannot tell what it does,
// and a prepared tool also needs the title he picks it by. A request may still lack a title.
func (c *CompanyTool) Validate() error {
	var errs v1alpha1.FieldErrors
	errs = append(errs, v1alpha1.ValidateObjectMeta(c.Metadata)...)
	if strings.TrimSpace(c.Spec.Description) == "" {
		errs.Append("spec.description", v1alpha1.ErrRequiredField)
	}
	if c.Spec.Toolset != nil {
		if strings.TrimSpace(c.Spec.Title) == "" {
			errs.Append("spec.title", v1alpha1.ErrRequiredField)
		}
		if kind, _ := c.Spec.Toolset["type"].(string); strings.TrimSpace(kind) == "" {
			errs.Append("spec.toolset.type", v1alpha1.ErrRequiredField)
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

func (c *CompanyTool) GetMetadata() *v1alpha1.ObjectMeta        { return &c.Metadata }
func (c *CompanyTool) SetMetadata(meta v1alpha1.ObjectMeta)     { c.Metadata = meta }
func (c *CompanyTool) MarshalSpec() (json.RawMessage, error)    { return json.Marshal(c.Spec) }
func (c *CompanyTool) UnmarshalSpec(data json.RawMessage) error { return json.Unmarshal(data, &c.Spec) }
func (c *CompanyTool) MarshalStatus() (json.RawMessage, error) {
	return v1alpha1.MarshalStatusForStorage(c.Status)
}
func (c *CompanyTool) UnmarshalStatus(data json.RawMessage) error {
	return v1alpha1.UnmarshalStatusFromStorage(data, &c.Status)
}
