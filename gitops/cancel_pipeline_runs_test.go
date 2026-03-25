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

package gitops_test

import (
	"time"

	"github.com/konflux-ci/integration-service/gitops"
	"github.com/konflux-ci/integration-service/helpers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	tektonv1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

var _ = Describe("CancelPipelineRuns", func() {
	var (
		testLogger         = helpers.IntegrationLogger{Logger: GinkgoLogr}
		namespace          = "default"
		inProgressPLR      *tektonv1.PipelineRun
		completedPLR       *tektonv1.PipelineRun
		pipelineRunsToTest []tektonv1.PipelineRun
	)

	BeforeEach(func() {
		// Create an in-progress PipelineRun with finalizer
		inProgressPLR = &tektonv1.PipelineRun{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "in-progress-plr",
				Namespace: namespace,
				Finalizers: []string{
					helpers.IntegrationPipelineRunFinalizer,
				},
			},
			Spec: tektonv1.PipelineRunSpec{},
		}
		Expect(k8sClient.Create(ctx, inProgressPLR)).To(Succeed())

		// Create a completed PipelineRun with finalizer
		completedPLR = &tektonv1.PipelineRun{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "completed-plr",
				Namespace: namespace,
				Finalizers: []string{
					helpers.IntegrationPipelineRunFinalizer,
				},
			},
			Spec: tektonv1.PipelineRunSpec{},
			Status: tektonv1.PipelineRunStatus{
				PipelineRunStatusFields: tektonv1.PipelineRunStatusFields{
					CompletionTime: &metav1.Time{Time: time.Now()},
				},
			},
		}
		Expect(k8sClient.Create(ctx, completedPLR)).To(Succeed())

		// Wait for the resources to be created
		Eventually(func() bool {
			err := k8sClient.Get(ctx, types.NamespacedName{Name: inProgressPLR.Name, Namespace: namespace}, inProgressPLR)
			return err == nil
		}, time.Second*10).Should(BeTrue())

		Eventually(func() bool {
			err := k8sClient.Get(ctx, types.NamespacedName{Name: completedPLR.Name, Namespace: namespace}, completedPLR)
			return err == nil
		}, time.Second*10).Should(BeTrue())

		// Update completed PLR status
		completedPLR.Status.CompletionTime = &metav1.Time{Time: time.Now()}
		Expect(k8sClient.Status().Update(ctx, completedPLR)).To(Succeed())

		pipelineRunsToTest = []tektonv1.PipelineRun{*inProgressPLR, *completedPLR}
	})

	AfterEach(func() {
		// Clean up test resources
		_ = k8sClient.Delete(ctx, inProgressPLR)
		_ = k8sClient.Delete(ctx, completedPLR)
	})

	It("should remove finalizers from both in-progress and completed PipelineRuns", func() {
		// Call CancelPipelineRuns
		err := gitops.CancelPipelineRuns(k8sClient, ctx, testLogger, pipelineRunsToTest)
		Expect(err).ToNot(HaveOccurred())

		// Verify that finalizer was removed from in-progress PLR
		Eventually(func() bool {
			err := k8sClient.Get(ctx, types.NamespacedName{Name: inProgressPLR.Name, Namespace: namespace}, inProgressPLR)
			if err != nil {
				return false
			}
			return !controllerutil.ContainsFinalizer(inProgressPLR, helpers.IntegrationPipelineRunFinalizer)
		}, time.Second*10).Should(BeTrue())

		// Verify that finalizer was removed from completed PLR
		Eventually(func() bool {
			err := k8sClient.Get(ctx, types.NamespacedName{Name: completedPLR.Name, Namespace: namespace}, completedPLR)
			if err != nil {
				return false
			}
			return !controllerutil.ContainsFinalizer(completedPLR, helpers.IntegrationPipelineRunFinalizer)
		}, time.Second*10).Should(BeTrue())

		// Verify that in-progress PLR was cancelled
		err = k8sClient.Get(ctx, types.NamespacedName{Name: inProgressPLR.Name, Namespace: namespace}, inProgressPLR)
		Expect(err).ToNot(HaveOccurred())
		Expect(inProgressPLR.Spec.Status).To(Equal(tektonv1.PipelineRunSpecStatusCancelledRunFinally))
		Expect(inProgressPLR.Annotations[gitops.PRGroupCancelledAnnotation]).To(Equal("true"))

		// Verify that completed PLR was NOT cancelled (status unchanged)
		err = k8sClient.Get(ctx, types.NamespacedName{Name: completedPLR.Name, Namespace: namespace}, completedPLR)
		Expect(err).ToNot(HaveOccurred())
		Expect(completedPLR.Spec.Status).ToNot(Equal(tektonv1.PipelineRunSpecStatusCancelledRunFinally))
	})
})
