// Copyright 2026 The Sigstore Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package app

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc/metadata"
)

func TestUnaryRequestID(t *testing.T) {
	long := strings.Repeat("a", maxRequestIDLen+1)
	tests := []struct {
		name string
		ctx  context.Context
		want string // empty if generated
	}{
		{name: "no metadata", ctx: t.Context()},
		{name: "no ID", ctx: metadata.NewIncomingContext(t.Context(), metadata.Pairs("other", "value"))},
		{name: "empty ID", ctx: metadata.NewIncomingContext(t.Context(), metadata.Pairs("x-request-id", ""))},
		{name: "client ID", ctx: metadata.NewIncomingContext(t.Context(), metadata.Pairs("x-request-id", "client-id")), want: "client-id"},
		{name: "several IDs", ctx: metadata.NewIncomingContext(t.Context(), metadata.Pairs("x-request-id", "first", "x-request-id", "second")), want: "first"},
		{name: "long ID", ctx: metadata.NewIncomingContext(t.Context(), metadata.Pairs("x-request-id", long)), want: long[:maxRequestIDLen]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			_, err := unaryRequestID(tt.ctx, nil, nil, func(ctx context.Context, _ any) (any, error) {
				got = metadata.ValueFromIncomingContext(ctx, "x-request-id")
				return nil, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 {
				t.Fatalf("got IDs %q, want exactly one", got)
			}
			if tt.want == "" {
				if len(got[0]) != 8 {
					t.Errorf("got %q, want a generated 8-character ID", got[0])
				}
			} else if got[0] != tt.want {
				t.Errorf("got %q, want %q", got[0], tt.want)
			}
		})
	}
}
