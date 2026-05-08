package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var sampleYAML = []byte(`
name: "test-plan"
version: "0.1.0"
description: "A test plan."
agents_used:
  - "Athena"
  - "Apollo"
inputs:
  - name: "product_name"
    type: "string"
    required: true
    description: "Product name."
checkpoints:
  - id: "step-1"
    agent: "Athena"
    action: "research"
    depends_on: []
    outputs:
      - "out1.md"
  - id: "step-2"
    agent: "Apollo"
    action: "draft"
    depends_on:
      - "step-1"
    outputs:
      - "out2.md"
  - id: "step-3"
    agent: "Apollo"
    action: "finalize"
    depends_on:
      - "step-1"
    outputs:
      - "out3.md"
  - id: "step-4"
    agent: "Apollo"
    action: "assemble"
    depends_on:
      - "step-2"
      - "step-3"
    outputs:
      - "out4.md"
`)

func TestParse(t *testing.T) {
	spec, err := Parse(sampleYAML)
	require.NoError(t, err)
	assert.Equal(t, "test-plan", spec.Name)
	assert.Equal(t, "0.1.0", spec.Version)
	assert.Len(t, spec.Checkpoints, 4)
	assert.Len(t, spec.Inputs, 1)
	assert.Equal(t, "step-1", spec.Checkpoints[0].ID)
	assert.Equal(t, []string{"step-2", "step-3"}, spec.Checkpoints[3].DependsOn)
}

func TestParseInvalid(t *testing.T) {
	_, err := Parse([]byte(`{{{invalid`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "plan: parse:")
}

func TestValidate(t *testing.T) {
	spec, err := Parse(sampleYAML)
	require.NoError(t, err)
	require.NoError(t, Validate(spec))
}

func TestValidateNil(t *testing.T) {
	err := Validate(nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nil")
}

func TestValidateEmpty(t *testing.T) {
	err := Validate(&Spec{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least one checkpoint")
}

func TestValidateDuplicateID(t *testing.T) {
	spec := &Spec{
		Checkpoints: []Step{
			{ID: "a", Agent: "X", Action: "do"},
			{ID: "a", Agent: "Y", Action: "do"},
		},
	}
	err := Validate(spec)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate")
}

func TestValidateEmptyID(t *testing.T) {
	spec := &Spec{
		Checkpoints: []Step{
			{ID: "", Agent: "X", Action: "do"},
		},
	}
	err := Validate(spec)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty ID")
}

func TestValidateMissingDep(t *testing.T) {
	spec := &Spec{
		Checkpoints: []Step{
			{ID: "a", Agent: "X", Action: "do", DependsOn: []string{"nonexistent"}},
		},
	}
	err := Validate(spec)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown step")
}

func TestValidateCycle(t *testing.T) {
	spec := &Spec{
		Checkpoints: []Step{
			{ID: "a", Agent: "X", Action: "do", DependsOn: []string{"b"}},
			{ID: "b", Agent: "X", Action: "do", DependsOn: []string{"a"}},
		},
	}
	err := Validate(spec)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
}

func TestTopoSort(t *testing.T) {
	steps := []Step{
		{ID: "a"},
		{ID: "b", DependsOn: []string{"a"}},
		{ID: "c", DependsOn: []string{"b"}},
	}
	layers, err := TopoSort(steps)
	require.NoError(t, err)
	require.Len(t, layers, 3)
	assert.Equal(t, "a", layers[0][0].ID)
	assert.Equal(t, "b", layers[1][0].ID)
	assert.Equal(t, "c", layers[2][0].ID)
}

func TestTopoSortParallel(t *testing.T) {
	steps := []Step{
		{ID: "root"},
		{ID: "b", DependsOn: []string{"root"}},
		{ID: "c", DependsOn: []string{"root"}},
		{ID: "d", DependsOn: []string{"b", "c"}},
	}
	layers, err := TopoSort(steps)
	require.NoError(t, err)
	require.Len(t, layers, 3)

	// Layer 0: root
	assert.Len(t, layers[0], 1)
	assert.Equal(t, "root", layers[0][0].ID)

	// Layer 1: b and c (parallel)
	assert.Len(t, layers[1], 2)
	ids := []string{layers[1][0].ID, layers[1][1].ID}
	assert.ElementsMatch(t, []string{"b", "c"}, ids)

	// Layer 2: d
	assert.Len(t, layers[2], 1)
	assert.Equal(t, "d", layers[2][0].ID)
}

func TestTopoSortCycle(t *testing.T) {
	steps := []Step{
		{ID: "a", DependsOn: []string{"c"}},
		{ID: "b", DependsOn: []string{"a"}},
		{ID: "c", DependsOn: []string{"b"}},
	}
	_, err := TopoSort(steps)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
}

func TestTopoSortEmpty(t *testing.T) {
	layers, err := TopoSort(nil)
	require.NoError(t, err)
	assert.Nil(t, layers)
}
