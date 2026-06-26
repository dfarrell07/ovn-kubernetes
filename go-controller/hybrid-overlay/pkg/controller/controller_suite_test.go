// SPDX-FileCopyrightText: Copyright The OVN-Kubernetes Contributors
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"os"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func init() {
	os.Setenv("KUBE_FEATURE_AtomicFIFO", "false")
	os.Setenv("KUBE_FEATURE_StaleControllerConsistencyDaemonSet", "false")
	os.Setenv("KUBE_FEATURE_StaleControllerConsistencyStatefulSet", "false")
	os.Setenv("KUBE_FEATURE_StaleControllerConsistencyReplicaSet", "false")
	os.Setenv("KUBE_FEATURE_StaleControllerConsistencyJob", "false")
	os.Setenv("KUBE_FEATURE_WatchListClient", "false")
}

func TestHybridOverlayControllerSuite(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Hybrid Overlay Controller Suite")
}
