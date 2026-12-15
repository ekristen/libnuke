package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testResourceA    = "ResourceA"
	testServiceA1    = "ServiceA1"
	testAlternativeA = "AlternativeA"
	testAlternativeC = "AlternativeC"
	testAlternativeE = "AlternativeE"
	testResourceB    = "ResourceB"
	testResourceC    = "ResourceC"
	testResourceD    = "ResourceD"
	testResourceE    = "ResourceE"
	testResourceF    = "ResourceF"
	testServiceA2    = "ServiceA2"
	testServiceA3    = "ServiceA3"
)

var emptyCollection []Collection
var emptyMapping = map[string]string{}
var baseCollection = Collection{testResourceA, testResourceB, testResourceC, testResourceD, testResourceE, testResourceF}
var baseGlobCollection = Collection{testServiceA1, testServiceA2, testServiceA3,
	"ServiceB1", "ServiceB2", "ServiceB3", "ServiceC1", "ServiceC2", "ServiceC3"}

func TestResolveResourceTypes(t *testing.T) {
	cases := []struct {
		name         string
		base         Collection
		includes     []Collection
		excludes     []Collection
		alternatives []Collection
		mapping      map[string]string
		expected     Collection
	}{
		{
			name:         "empty",
			base:         Collection{},
			includes:     emptyCollection,
			excludes:     emptyCollection,
			alternatives: emptyCollection,
			mapping:      emptyMapping,
			expected:     Collection{},
		},
		{
			name:         "base",
			base:         baseCollection,
			includes:     emptyCollection,
			excludes:     emptyCollection,
			alternatives: emptyCollection,
			mapping:      emptyMapping,
			expected:     baseCollection,
		},
		{
			name:         "includes",
			base:         baseCollection,
			includes:     []Collection{{testResourceA, testResourceB, testResourceC}},
			excludes:     emptyCollection,
			alternatives: emptyCollection,
			mapping:      emptyMapping,
			expected:     Collection{testResourceA, testResourceB, testResourceC},
		},
		{
			name:         "excludes",
			base:         baseCollection,
			includes:     emptyCollection,
			excludes:     []Collection{{testResourceA, testResourceB, testResourceC}},
			alternatives: emptyCollection,
			mapping:      emptyMapping,
			expected:     Collection{testResourceD, testResourceE, testResourceF},
		},
		{
			name: "alternatives",
			base: Collection{
				testResourceA,
				testResourceB,
				testResourceC,
				testResourceD,
				testResourceE,
				testResourceF,
				testAlternativeA,
				testAlternativeC,
				testAlternativeE,
			},
			includes:     emptyCollection,
			excludes:     emptyCollection,
			alternatives: []Collection{{testAlternativeA, testAlternativeC, testAlternativeE}},
			mapping: map[string]string{
				testAlternativeA: testResourceA,
				testAlternativeC: testResourceC,
				testAlternativeE: testResourceE,
			},
			expected: Collection{testResourceB, testResourceD, testResourceF, testAlternativeA, testAlternativeC, testAlternativeE},
		},
		{
			name: "includes and excludes",
			base: baseCollection,
			includes: []Collection{
				{testResourceA, testResourceB, testResourceC},
			},
			excludes: []Collection{
				{testResourceA, testResourceB, testResourceC},
			},
			alternatives: emptyCollection,
			mapping:      emptyMapping,
			expected:     Collection{},
		},
		{
			name:     "excludes and alternatives",
			base:     baseCollection,
			includes: emptyCollection,
			excludes: []Collection{
				{testResourceB, testResourceC},
			},
			alternatives: []Collection{
				{testAlternativeA, testAlternativeC, testAlternativeE},
			},
			mapping: map[string]string{
				testAlternativeA: testResourceA,
				testAlternativeC: testResourceC,
				testAlternativeE: testResourceE,
			},
			expected: Collection{testResourceD, testResourceF, testAlternativeA, testAlternativeC, testAlternativeE},
		},
		{
			name:     "includes and excludes with globs",
			base:     baseGlobCollection,
			includes: emptyCollection,
			excludes: []Collection{
				{"ServiceB*"},
			},
			expected: Collection{testServiceA1, testServiceA2, testServiceA3, "ServiceC1", "ServiceC2", "ServiceC3"},
		},
		{
			name: "excludes and includes with globs",
			base: baseGlobCollection,
			includes: []Collection{
				{"ServiceA*"},
			},
			excludes: []Collection{
				{testServiceA2, testServiceA3},
			},
			expected: Collection{testServiceA1},
		},
		{
			name: "excludes and includes with globs variant",
			base: baseGlobCollection,
			includes: []Collection{
				{"ServiceA*", "ServiceB*"},
			},
			excludes: []Collection{
				{testServiceA2, testServiceA3, "ServiceB2", "ServiceB3"},
			},
			expected: Collection{testServiceA1, "ServiceB1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actual := ResolveResourceTypes(tc.base, tc.includes, tc.excludes, tc.alternatives, tc.mapping)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
