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
	"crypto/rand"
	"encoding/base64"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	requestIDMetadataKey = "x-request-id"
	maxRequestIDLen      = 128
)

// unaryRequestID sets the request ID that pkg/log adds to each log line. It
// keeps an ID sent by the client, up to maxRequestIDLen bytes, and otherwise
// generates one.
func unaryRequestID(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md = metadata.MD{}
	}
	var id string
	if vals := md.Get(requestIDMetadataKey); len(vals) > 0 {
		id = vals[0]
	}
	if id == "" {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		id = base64.RawURLEncoding.EncodeToString(b)
	}
	if len(id) > maxRequestIDLen {
		id = id[:maxRequestIDLen]
	}
	md.Set(requestIDMetadataKey, id)
	return handler(metadata.NewIncomingContext(ctx, md), req)
}
