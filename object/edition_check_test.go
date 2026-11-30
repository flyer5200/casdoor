// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import (
	"errors"
	"testing"

	"github.com/casdoor/casdoor/edition"
	"github.com/casdoor/casdoor/ee/gm"
)

func TestCommunityApplicationExclusiveSignin(t *testing.T) {
	if edition.Get() != edition.Community {
		t.Skip("requires community edition")
	}

	for _, limit := range []int{0, 1, 2} {
		application := &Application{EnableExclusiveSignin: true, MaxSessions: limit}
		if err := CheckApplicationEdition(application); err != nil {
			t.Errorf("application exclusive sign-in with MaxSessions=%d: %v", limit, err)
		}
	}
}

func TestCommunityExclusiveSigninLeavesOtherEditionChecksInPlace(t *testing.T) {
	if edition.Get() != edition.Community {
		t.Skip("requires community edition")
	}

	tests := []struct {
		name        string
		check       func() error
		wantEdition string
		wantFeature string
	}{
		{"organization exclusive sign-in", func() error {
			return CheckOrganizationEdition(&Organization{EnableExclusiveSignin: true})
		}, edition.Commercial, edition.FeatureExclusiveSignin},
		{"application inactivity timeout", func() error {
			return CheckApplicationEdition(&Application{EnableExclusiveSignin: true, InactiveTimeoutMinutes: 10})
		}, edition.Commercial, edition.FeatureInactiveTimeout},
		{"application mobile one-click", func() error {
			return CheckApplicationEdition(&Application{EnableExclusiveSignin: true, GrantTypes: []string{MobileOneClickGrantType}})
		}, edition.Commercial, edition.FeatureMobileOneClick},
		{"application SM2 signing", func() error {
			return CheckApplicationEdition(&Application{EnableExclusiveSignin: true, TokenSigningMethod: gm.Alg})
		}, edition.Enterprise, edition.FeatureGuomi},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.check()
			var required *edition.RequiredError
			if !errors.As(err, &required) || required.Edition != tt.wantEdition || required.Feature != tt.wantFeature {
				t.Fatalf("got %v, want %s license requirement for %s", err, tt.wantEdition, tt.wantFeature)
			}
		})
	}
}
