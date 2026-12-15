package registry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ekristen/libnuke/pkg/resource"
)

const (
	testName   = "test"
	testName2  = "test2"
	testFirst  = "First"
	testOpsOne = "OpsOne"
)

type TestLister struct{}

func (l TestLister) List(_ context.Context, o interface{}) ([]resource.Resource, error) {
	return nil, nil
}
func (l TestLister) Close() {}

func Test_RegisterNoScope(t *testing.T) {
	ClearRegistry()

	Register(&Registration{
		Name:   testName,
		Lister: TestLister{},
	})

	assert.Len(t, registrations, 1)

	reg := GetRegistration(testName)
	assert.Equal(t, DefaultScope, reg.Scope)
	assert.Equal(t, testName, reg.Name)
}

func Test_RegisterResources(t *testing.T) {
	ClearRegistry()

	Register(&Registration{
		Name:   testName,
		Scope:  testName,
		Lister: TestLister{},
		DeprecatedAliases: []string{
			testName2,
		},
	})

	if len(registrations) != 1 {
		t.Errorf("expected 1 registration, got %d", len(registrations))
	}

	listers := GetListers()
	assert.Len(t, listers, 1)

	scopeListers := GetListersForScope(testName)
	assert.Len(t, scopeListers, 1)

	names := GetNamesForScope(testName)
	assert.Len(t, names, 1)

	deprecatedMapping := GetDeprecatedResourceTypeMapping()
	assert.Len(t, deprecatedMapping, 1)
	assert.Equal(t, testName, deprecatedMapping[testName2])
}

func Test_RegisterResourcesDouble(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
		}
	}()

	Register(&Registration{
		Name:   testName,
		Scope:  testName,
		Lister: TestLister{},
	})

	Register(&Registration{
		Name:   testName,
		Scope:  testName,
		Lister: TestLister{},
	})
}

func Test_Sorted(t *testing.T) {
	Register(&Registration{
		Name:   "Second",
		Scope:  testName,
		Lister: TestLister{},
		DependsOn: []string{
			testFirst,
		},
	})

	Register(&Registration{
		Name:   testFirst,
		Scope:  testName,
		Lister: TestLister{},
	})

	Register(&Registration{
		Name:   "Third",
		Scope:  testName,
		Lister: TestLister{},
		DependsOn: []string{
			"Second",
		},
	})

	Register(&Registration{
		Name:   "Fourth",
		Scope:  testName,
		Lister: TestLister{},
		DependsOn: []string{
			testFirst,
		},
	})

	names := GetNames()
	assert.Len(t, names, 5)
}

func Test_RegisterResourcesWithAlternative(t *testing.T) {
	ClearRegistry()

	Register(&Registration{
		Name:                testName,
		Scope:               testName,
		Lister:              TestLister{},
		AlternativeResource: testName2,
	})

	Register(&Registration{
		Name:   testName2,
		Scope:  testName,
		Lister: TestLister{},
	})

	assert.Len(t, registrations, 2)

	deprecatedMapping := GetAlternativeResourceTypeMapping()
	assert.Len(t, deprecatedMapping, 1)
	assert.Equal(t, testName, deprecatedMapping[testName2])
}

func Test_RegisterResourcesWithDuplicateAlternative(t *testing.T) {
	ClearRegistry()

	// Note: this is necessary to test the panic when using coverage and multiple tests
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	Register(&Registration{
		Name:                testName,
		Scope:               testName,
		Lister:              TestLister{},
		AlternativeResource: testName2,
	})

	assert.PanicsWithValue(t, `an alternative resource mapping for test2 already exists`, func() {
		Register(&Registration{
			Name:                testName2,
			Scope:               testName,
			Lister:              TestLister{},
			AlternativeResource: testName2,
		})
	})
}

func Test_GetRegistrations(t *testing.T) {
	ClearRegistry()

	Register(&Registration{
		Name:   testName,
		Scope:  testName,
		Lister: TestLister{},
	})

	regs := GetRegistrations()
	assert.Len(t, regs, 1)
}

func Test_GetLister(t *testing.T) {
	ClearRegistry()

	Register(&Registration{
		Name:   testName,
		Scope:  testName,
		Lister: TestLister{},
	})

	l := GetLister(testName)
	assert.NotNil(t, l)
}

func Test_GetListersV2_CircularDependency(t *testing.T) {
	ClearRegistry()

	// Note: this is necessary to test the panic when using coverage and multiple tests
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	Register(&Registration{
		Name:   "A",
		Scope:  testName,
		Lister: TestLister{},
		DependsOn: []string{
			"B",
			"C",
		},
	})

	Register(&Registration{
		Name:   "B",
		Scope:  testName,
		Lister: TestLister{},
		DependsOn: []string{
			"A",
			"C",
		},
	})

	Register(&Registration{
		Name:   "C",
		Scope:  testName,
		Lister: TestLister{},
	})

	assert.Panics(t, func() {
		GetListersV2()
	})
}

func TestExpandNames(t *testing.T) {
	ClearRegistry()

	// Note: this is necessary to test the panic when using coverage and multiple tests
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	rs := []string{testOpsOne, "OpsTwo", "TestingOne", "TestingTwo"}

	for _, r := range rs {
		Register(&Registration{
			Name:   r,
			Scope:  testName,
			Lister: TestLister{},
		})
	}

	cases := []struct {
		name     string
		expected []string
	}{
		{
			name:     "Ops*",
			expected: []string{testOpsOne, "OpsTwo"},
		},
		{
			name:     testOpsOne,
			expected: []string{testOpsOne},
		},
		{
			name:     "OpsThree",
			expected: []string{"OpsThree"},
		},
		{
			name:     "Ops* Testing*",
			expected: []string{"Ops* Testing*"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expanded := ExpandNames([]string{c.name})

			assert.Equal(t, c.expected, expanded)
		})
	}
}
