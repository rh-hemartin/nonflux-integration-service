/*
Copyright 2022 Red Hat Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package gitops

import (
	"testing"

	"github.com/konflux-ci/integration-service/helpers"
	tektonv1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"knative.dev/pkg/apis"
	v1 "knative.dev/pkg/apis/duck/v1"
)

// TestHasPipelineRunFinished verifies the HasPipelineRunFinished helper function
// correctly identifies completed vs in-progress PipelineRuns
func TestHasPipelineRunFinished(t *testing.T) {
	tests := []struct {
		name     string
		plr      *tektonv1.PipelineRun
		expected bool
	}{
		{
			name: "in-progress PipelineRun returns false",
			plr: &tektonv1.PipelineRun{
				Status: tektonv1.PipelineRunStatus{
					Status: v1.Status{
						Conditions: v1.Conditions{
							apis.Condition{
								Type:   apis.ConditionSucceeded,
								Status: "Unknown",
								Reason: "Running",
							},
						},
					},
				},
			},
			expected: false,
		},
		{
			name: "succeeded PipelineRun returns true",
			plr: &tektonv1.PipelineRun{
				Status: tektonv1.PipelineRunStatus{
					Status: v1.Status{
						Conditions: v1.Conditions{
							apis.Condition{
								Type:   apis.ConditionSucceeded,
								Status: "True",
								Reason: "Succeeded",
							},
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "failed PipelineRun returns true",
			plr: &tektonv1.PipelineRun{
				Status: tektonv1.PipelineRunStatus{
					Status: v1.Status{
						Conditions: v1.Conditions{
							apis.Condition{
								Type:   apis.ConditionSucceeded,
								Status: "False",
								Reason: "Failed",
							},
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "cancelled PipelineRun returns true",
			plr: &tektonv1.PipelineRun{
				Status: tektonv1.PipelineRunStatus{
					Status: v1.Status{
						Conditions: v1.Conditions{
							apis.Condition{
								Type:   apis.ConditionSucceeded,
								Status: "False",
								Reason: "Cancelled",
							},
						},
					},
				},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := helpers.HasPipelineRunFinished(tt.plr)
			if result != tt.expected {
				t.Errorf("HasPipelineRunFinished() = %v, want %v", result, tt.expected)
			}
		})
	}
}
