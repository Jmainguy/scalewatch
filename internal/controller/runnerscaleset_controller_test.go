/*
Copyright 2024.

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

package controller

import (
	"context"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	scalewatchv1alpha1 "github.com/jmainguy/scalewatch/api/v1alpha1"
)

var _ = Describe("RunnerScaleSet Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}
		runnerscaleset := &scalewatchv1alpha1.RunnerScaleSet{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind RunnerScaleSet")
			err := k8sClient.Get(ctx, typeNamespacedName, runnerscaleset)
			if err != nil && errors.IsNotFound(err) {
				resource := &scalewatchv1alpha1.RunnerScaleSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: scalewatchv1alpha1.RunnerScaleSetSpec{Name: resourceName, GithubConfigSecret: "runner-auth", GithubConfigURL: "https://github.com/example"},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &scalewatchv1alpha1.RunnerScaleSet{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance RunnerScaleSet")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "runner-auth", Namespace: "default"}, StringData: map[string]string{"github_token": "test"}}
			Expect(k8sClient.Create(ctx, secret)).To(Succeed())
			DeferCleanup(func() { Expect(k8sClient.Delete(ctx, secret)).To(Succeed()) })
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.URL.Path {
				case "/enterprises/example/actions/runners/registration-token":
					w.WriteHeader(http.StatusCreated)
					fmt.Fprint(w, `{"token":"registration"}`)
				case "/actions/runner-registration":
					fmt.Fprintf(w, `{"url":"http://%s","token":"pipeline"}`, req.Host)
				case "/_apis/runtime/runnerscalesets":
					fmt.Fprint(w, `{"value":[{"name":"test-resource","status":"online"}]}`)
				default:
					http.NotFound(w, req)
				}
			}))
			DeferCleanup(server.Close)
			previousBase := ghAPIBase
			ghAPIBase = server.URL
			DeferCleanup(func() { ghAPIBase = previousBase })
			By("Reconciling the created resource")
			controllerReconciler := &RunnerScaleSetReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(k8sClient.Get(ctx, typeNamespacedName, runnerscaleset)).To(Succeed())
			Expect(runnerscaleset.Status.State).To(Equal("Online"))
		})
	})
})
