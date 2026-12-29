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

package email

import "testing"

func TestIsValid(t *testing.T) {
	tests := map[string]bool{
		"foo@example.com":              true,
		"Foo.Bar+tag@sub.example.com":  true,
		"foo@example.com.":             true,
		`"foo"@example.com`:            false,
		"foo@m\u00fcller.example":      true,
		"":                             false,
		"foo":                          false,
		"foo@":                         false,
		"@example.com":                 false,
		"foo@localhost":                false,
		"foo@127.0.0.1":                false,
		"foo..bar@example.com":         false,
		"foo@bar@example.com":          false,
		"foo bar@example.com":          false,
		"foo@example.com\n":            false,
		"Foo <foo@example.com>":        false,
		"https://foo@example.com/path": false,
	}
	for s, want := range tests {
		if got := IsValid(s); got != want {
			t.Errorf("IsValid(%q) = %t, want %t", s, got, want)
		}
	}
}
