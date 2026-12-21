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

package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Run e2e tests using the Ginkgo runner.
func TestE2E(t *testing.T) {
	// This suite installs and removes cluster-wide resources. Never inherit
	// the developer's active kubectl context.
	cluster := os.Getenv("KIND_CLUSTER")
	if cluster == "" {
		t.Skip("set KIND_CLUSTER to a disposable Kind cluster to run e2e tests")
	}
	config, err := exec.Command("kind", "get", "kubeconfig", "--name", cluster).Output()
	if err != nil || len(config) == 0 {
		t.Fatalf("cannot get kubeconfig for Kind cluster %q: %v", cluster, err)
	}
	path := filepath.Join(t.TempDir(), "kubeconfig")
	if err := os.WriteFile(path, config, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", path)
	RegisterFailHandler(Fail)
	fmt.Fprintf(GinkgoWriter, "Starting scalewatch suite\n")
	RunSpecs(t, "e2e suite")
}
