// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

// Package common holds helpers shared by the cluster-scoped and namespaced
// resource configurations.
package common

import (
	"fmt"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

const (
	// KubeconfigConnectionDetailsKey is the connection-details key under which the
	// kubeconfig is stored. It matches the default key expected by
	// provider-kubernetes ProviderConfig credential secretRefs.
	KubeconfigConnectionDetailsKey = "kubeconfig"

	kubeClusterName = "cks"
	kubeUserName    = "cks-user"
	kubeContextName = "cks"

	httpsScheme = "https://"
)

// CKSClusterBuildKubeconfig renders a credential-less kubeconfig for a
// coreweave_cks_cluster observation and returns it as connection details. The
// user entry is left empty on purpose: the CoreWeave API token never enters the
// connection secret, provider-kubernetes injects it through its CoreWeaveAPIToken
// identity. It returns nil while api_server_endpoint is not yet known, e.g. while
// the cluster is still being provisioned.
//
// Its signature matches config.AdditionalConnectionDetailsFn so it can be
// assigned directly to r.Sensitive.AdditionalConnectionDetailsFn.
func CKSClusterBuildKubeconfig(attr map[string]any) (map[string][]byte, error) {
	endpoint, _ := fieldpath.Pave(attr).GetString("api_server_endpoint")
	if endpoint == "" {
		return nil, nil
	}
	if !strings.Contains(endpoint, "://") {
		endpoint = httpsScheme + endpoint
	}

	raw, err := clientcmd.Write(clientcmdapi.Config{
		Clusters: map[string]*clientcmdapi.Cluster{
			kubeClusterName: {Server: endpoint},
		},
		AuthInfos: map[string]*clientcmdapi.AuthInfo{
			kubeUserName: {},
		},
		Contexts: map[string]*clientcmdapi.Context{
			kubeContextName: {Cluster: kubeClusterName, AuthInfo: kubeUserName},
		},
		CurrentContext: kubeContextName,
	})
	if err != nil {
		return nil, fmt.Errorf("cannot serialize kubeconfig: %w", err)
	}
	return map[string][]byte{KubeconfigConnectionDetailsKey: raw}, nil
}
