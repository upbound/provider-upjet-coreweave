// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package common

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func wantKubeconfig(server string) map[string][]byte {
	return map[string][]byte{
		KubeconfigConnectionDetailsKey: []byte(`apiVersion: v1
clusters:
- cluster:
    server: ` + server + `
  name: cks
contexts:
- context:
    cluster: cks
    user: cks-user
  name: cks
current-context: cks
kind: Config
users:
- name: cks-user
  user: {}
`),
	}
}

func TestCKSClusterBuildKubeconfig(t *testing.T) {
	type args struct {
		attr map[string]any
	}
	type want struct {
		conn map[string][]byte
	}

	cases := map[string]struct {
		args args
		want want
	}{
		"BareHostname": {
			args: args{attr: map[string]any{"api_server_endpoint": "org-abc123.k8s.us-east-04a.coreweave.com"}},
			want: want{conn: wantKubeconfig("https://org-abc123.k8s.us-east-04a.coreweave.com")},
		},
		"EndpointWithScheme": {
			args: args{attr: map[string]any{"api_server_endpoint": "https://org-abc123.k8s.us-east-04a.coreweave.com"}},
			want: want{conn: wantKubeconfig("https://org-abc123.k8s.us-east-04a.coreweave.com")},
		},
		"EndpointNotYetKnown": {
			args: args{attr: map[string]any{}},
			want: want{conn: nil},
		},
		"EmptyEndpoint": {
			args: args{attr: map[string]any{"api_server_endpoint": ""}},
			want: want{conn: nil},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := CKSClusterBuildKubeconfig(tc.args.attr)
			if err != nil {
				t.Fatalf("CKSClusterBuildKubeconfig(...): unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want.conn, got); diff != "" {
				t.Errorf("CKSClusterBuildKubeconfig(...): -want, +got:\n%s", diff)
			}
		})
	}
}
