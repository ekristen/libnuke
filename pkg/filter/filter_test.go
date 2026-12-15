package filter_test

import (
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"

	"github.com/ekristen/libnuke/pkg/filter"
	"github.com/ekristen/libnuke/pkg/types"
)

const (
	testDefaultGroup = "default"
	testProp1        = "prop1"
	testProp2        = "prop2"
	testProp3        = "prop3"
	testResource1    = "resource1"
	testResource2    = "resource2"
	testGlobal       = "__global__"
	testValue        = "testing"
	testValue1       = "testing1"
	testValue2       = "testing2"
	testGroup1       = "group1"
	testGroup2       = "group2"
	testFoo          = "foo"
	testFo           = "fo"
	testBash         = "bash"
	testWoooosh      = "woooosh"
	testBar          = "bar"
	testValueOne     = "value1"
	testValueTwo     = "value2"
	testValueThree   = "value3"
	testFooo         = "fooo"
	testBish         = "bish"
	testBosh         = "bosh"
	testBush         = "bush"
	testBoooooosh    = "boooooosh"
	testBsh          = "bsh"
	testBaz          = "baz"
)

func init() {
	logrus.SetLevel(logrus.TraceLevel)
}

func testLogger() *logrus.Entry {
	return logrus.NewEntry(logrus.StandardLogger())
}

func TestFilter_Nil(t *testing.T) {
	f := filter.Filters{}

	assert.Nil(t, f.Get(testResource1))
}

func TestFilter_Global(t *testing.T) {
	f := filter.Filters{
		filter.Global: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
		},
		testResource1: []filter.Filter{
			{Property: testProp2, Type: filter.Glob, Value: testValueTwo},
		},
		testResource2: []filter.Filter{
			{Property: testProp3, Type: filter.Regex, Value: testValueThree},
		},
	}

	expected := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
			{Property: testProp2, Type: filter.Glob, Value: testValueTwo},
		},
		testResource2: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
			{Property: testProp3, Type: filter.Regex, Value: testValueThree},
		},
	}

	assert.Equal(t, expected[testResource1], f.Get(testResource1))
	assert.Equal(t, expected[testResource2], f.Get(testResource2))
}

func TestFilter_GroupsYAML(t *testing.T) {
	data, err := os.ReadFile("testdata/groups.yaml")
	assert.NoError(t, err)

	config := struct {
		Filters filter.Filters `yaml:"filters"`
	}{}

	err = yaml.Unmarshal(data, &config)
	assert.NoError(t, err)

	expected := filter.Filters{
		"Resource1": []filter.Filter{
			{Group: testDefaultGroup, Property: testProp1, Type: filter.Exact, Value: testValueOne, Values: []string{}},
			{Group: testDefaultGroup, Property: testProp2, Type: filter.Exact, Value: testValueTwo, Values: []string{}},
			{Group: "something-else", Property: testProp3, Type: filter.Exact, Value: testValueThree, Values: []string{}},
		},
		"Resource2": []filter.Filter{
			{Group: testDefaultGroup, Property: testProp2, Type: filter.Exact, Value: testValueTwo, Values: []string{}},
		},
	}

	assert.Equal(t, expected["Resource1"], config.Filters.Get("Resource1"))
	assert.Equal(t, expected["Resource2"], config.Filters.Get("Resource2"))
}

func TestFilter_GlobalYAML(t *testing.T) {
	data, err := os.ReadFile("testdata/global.yaml")
	assert.NoError(t, err)

	config := struct {
		Filters filter.Filters `yaml:"filters"`
	}{}

	err = yaml.Unmarshal(data, &config)
	assert.NoError(t, err)

	expected := filter.Filters{
		"Resource1": []filter.Filter{
			{Group: testDefaultGroup, Property: testProp3, Type: filter.Exact, Value: testValueThree, Values: []string{}},
			{Group: testDefaultGroup, Property: testProp1, Type: filter.Exact, Value: testValueOne, Values: []string{}},
		},
		"Resource2": []filter.Filter{
			{Group: testDefaultGroup, Property: testProp3, Type: filter.Exact, Value: testValueThree, Values: []string{}},
			{Group: testDefaultGroup, Property: testProp2, Type: filter.Exact, Value: testValueTwo, Values: []string{}},
		},
	}

	assert.Equal(t, expected["Resource1"], config.Filters.Get("Resource1"))
	assert.Equal(t, expected["Resource2"], config.Filters.Get("Resource2"))
}

func TestFilter_UnmarshalYAML_Error(t *testing.T) {
	invalidYAML := `
- invalid
- yaml
`

	var f filter.Filter
	err := yaml.Unmarshal([]byte(invalidYAML), &f)
	assert.Error(t, err, "expected an error when unmarshaling invalid YAML")
}

func TestFilter_GetByGroup(t *testing.T) {
	f := filter.Filters{
		testResource1: []filter.Filter{
			{Group: testDefaultGroup, Property: testProp1, Type: filter.Exact, Value: testValueOne},
		},
	}

	rf := f.GetByGroup(testResource1)

	for g, filters := range rf {
		assert.Equal(t, testDefaultGroup, g)
		assert.Len(t, filters, 1)
	}

	rf1 := f.GetByGroup("invalidResource1")
	assert.Nil(t, rf1)

	matched, err := f.Match("invalidResourceType", filter.Property(&TestResource{}), testLogger())
	assert.NoError(t, err)
	assert.False(t, matched)
}

func TestFilter_GetByGroupGlobal(t *testing.T) {
	f := filter.Filters{
		testGlobal: []filter.Filter{
			{Group: testDefaultGroup, Property: testProp1, Type: filter.Exact, Value: testValueOne},
		},
		testResource1: []filter.Filter{
			{Group: testDefaultGroup, Property: testProp2, Type: filter.Exact, Value: testValueTwo},
		},
	}

	rf := f.GetByGroup(testResource1)

	for g, filters := range rf {
		assert.Equal(t, testDefaultGroup, g)
		assert.Len(t, filters, 2)
		if len(filters) == 2 {
			assert.True(t, filters[0].Global)
			assert.False(t, filters[1].Global)
		}
	}

	rf1 := f.GetByGroup("invalidResource1")

	for g, filters := range rf1 {
		assert.Equal(t, testDefaultGroup, g)
		assert.Len(t, filters, 1)
		if len(filters) == 1 {
			assert.True(t, filters[0].Global)
		}
	}
}

func TestFilter_Match(t *testing.T) {
	cases := []struct {
		name      string
		resource  string
		resources []filter.Property
		filters   []filter.Filter
		filtered  bool
		error     bool
	}{
		{
			name:     "simple-filtered",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: []filter.Filter{
				{Property: testProp1, Type: filter.Exact, Value: testValue},
			},
			filtered: true,
			error:    false,
		},
		{
			name:     "simple-no-filtered",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{},
			},
			filters: []filter.Filter{
				{Property: testProp1, Type: filter.Exact, Value: testValue1},
			},
			filtered: false,
			error:    false,
		},
		{
			name:     "simple-no-filtered-invert",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: []filter.Filter{
				{Property: testProp1, Type: filter.Exact, Value: testValue, Invert: true},
			},
			filtered: false,
			error:    false,
		},
		{
			name:     "simple-filtered-invert",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{},
			},
			filters: []filter.Filter{
				{Property: testProp1, Type: filter.Exact, Value: testValue1, Invert: true},
			},
			filtered: true,
			error:    false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filters := filter.Filters{
				tc.resource: tc.filters,
			}

			for _, r := range tc.resources {
				res, err := filters.Match(tc.resource, r, testLogger())
				if tc.error {
					assert.Error(t, err)
				} else {
					assert.NoError(t, err)
				}

				assert.Equal(t, tc.filtered, res)
			}
		})
	}
}

func TestFilter_MatchGroup(t *testing.T) {
	cases := []struct {
		name      string
		resource  string
		resources []filter.Property
		filters   filter.Filters
		filtered  bool
		error     bool
	}{
		{
			name:     "single-group-filtered",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: filter.Filters{
				testResource1: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue},
				},
			},
			filtered: true,
			error:    false,
		},
		{
			name:     "single-group-filtered-global",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: filter.Filters{
				testGlobal: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue},
				},
				testResource1: []filter.Filter{
					{Property: testProp2, Type: filter.Exact, Value: testValue2},
				},
			},
			filtered: true,
			error:    false,
		},
		{
			name:     "single-group-filtered-local",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp2, testValue2),
				},
			},
			filters: filter.Filters{
				testGlobal: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue},
				},
				testResource1: []filter.Filter{
					{Property: testProp2, Type: filter.Exact, Value: testValue2},
				},
			},
			filtered: true,
			error:    false,
		},
		{
			name:     "single-group-not-filtered",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: filter.Filters{
				testResource1: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue1},
				},
			},
			filtered: false,
			error:    false,
		},
		{
			name:     "single-group-not-filtered-global",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue1),
				},
			},
			filters: filter.Filters{
				testGlobal: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue},
				},
				testResource1: []filter.Filter{
					{Property: testProp2, Type: filter.Exact, Value: testValue2},
				},
			},
			filtered: false,
			error:    false,
		},
		{
			name:     "multiple-group-filtered",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue).Set(testProp2, testValue2),
				},
			},
			filters: filter.Filters{
				testResource1: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue, Group: testGroup1},
					{Property: testProp2, Type: filter.Exact, Value: testValue2, Group: testGroup2},
				},
			},
			filtered: true,
			error:    false,
		},
		{
			name:     "multiple-group-filtered-global",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue).Set(testProp2, testValue2),
				},
			},
			filters: filter.Filters{
				testGlobal: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue, Group: testGroup1},
				},
				testResource1: []filter.Filter{
					{Property: testProp2, Type: filter.Exact, Value: testValue2, Group: testGroup2},
				},
			},
			filtered: true,
			error:    false,
		},
		{
			name:     "multiple-group-not-filtered",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue).Set(testProp2, testValue2),
				},
			},
			filters: filter.Filters{
				testResource1: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue, Group: testGroup1},
					{Property: testProp2, Type: filter.Exact, Value: testValue2, Group: testGroup2},
					{Property: testProp3, Type: filter.Exact, Value: "testing3", Group: "group3"},
				},
			},
			filtered: false,
			error:    false,
		},
		{
			name:     "multiple-group-not-filtered-global",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue).Set(testProp2, testValue2),
				},
			},
			filters: filter.Filters{
				testGlobal: []filter.Filter{
					{Property: testProp1, Type: filter.Exact, Value: testValue, Group: testGroup1},
				},
				testResource1: []filter.Filter{
					{Property: testProp2, Type: filter.Exact, Value: testValue2, Group: testGroup2},
					{Property: testProp3, Type: filter.Exact, Value: "testing3", Group: "group3"},
				},
			},
			filtered: false,
			error:    false,
		},
		{
			name:     "single-group-error",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: filter.Filters{
				testResource1: []filter.Filter{
					{Property: "no_stringer", Type: filter.Exact, Value: testValue},
				},
			},
			filtered: false,
			// TODO: add in log handler checks for error as this throws a warning
			error: false,
		},
		{
			name:     "single-group-invalid-type",
			resource: testResource1,
			resources: []filter.Property{
				&TestResource{
					Props: types.NewProperties().Set(testProp1, testValue),
				},
			},
			filters: filter.Filters{
				testResource1: []filter.Filter{
					{Property: testProp1, Type: "NonExistent", Value: testValue},
				},
			},
			filtered: false,
			error:    true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, r := range tc.resources {
				res, err := tc.filters.Match(tc.resource, r, testLogger())
				if tc.error {
					assert.Error(t, err)
				} else {
					assert.NoError(t, err)
				}

				assert.Equal(t, tc.filtered, res)
			}
		})
	}
}

func TestFilter_NewExactFilter(t *testing.T) {
	f := filter.NewExactFilter(testValue)

	assert.Equal(t, f.Type, filter.Exact)
	assert.Equal(t, f.Group, testDefaultGroup)

	b1, err := f.Match(testValue)
	assert.NoError(t, err)
	assert.True(t, b1)

	b2, err := f.Match("test")
	assert.NoError(t, err)
	assert.False(t, b2)
}

func TestFilter_Validation(t *testing.T) {
	cases := []struct {
		name  string
		yaml  string
		error bool
	}{
		{
			yaml: `{"type":"exact","value":"foo"}`,
		},
		{
			yaml:  `{"type":"exact"}`,
			error: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.yaml, func(t *testing.T) {
			var f filter.Filter

			err := yaml.Unmarshal([]byte(tc.yaml), &f)
			if err != nil {
				t.Fatal(err)
			}

			errValidate := f.Validate()
			if tc.error {
				assert.Error(t, errValidate)
			} else {
				assert.Equal(t, testDefaultGroup, f.Group)
				assert.NoError(t, errValidate)
			}
		})
	}
}

func TestFilter_UnmarshalFilter(t *testing.T) {
	past := time.Now().UTC().Add(-24 * time.Hour)
	future := time.Now().UTC().Add(24 * time.Hour)
	cases := []struct {
		name            string
		yaml            string
		match, mismatch []string
		error           bool
		yamlError       bool
	}{
		{
			yaml:     testFoo,
			match:    []string{testFoo},
			mismatch: []string{testFo, testFooo, "o", testFo},
		},
		{
			yaml:     `{"type":"exact","value":"foo"}`,
			match:    []string{testFoo},
			mismatch: []string{testFo, testFooo, "o", testFo},
		},
		{
			yaml:     `{"type":"glob","value":"b*sh"}`,
			match:    []string{testBish, testBash, testBosh, testBush, testBoooooosh, testBsh},
			mismatch: []string{testWoooosh, testFooo, "o", testFo},
		},
		{
			yaml:     `{"type":"glob","value":"b?sh"}`,
			match:    []string{testBish, testBash, testBosh, testBush},
			mismatch: []string{testWoooosh, testFooo, "o", testFo, testBoooooosh, testBsh},
		},
		{
			yaml:     `{"type":"regex","value":"b[iao]sh"}`,
			match:    []string{testBish, testBash, testBosh},
			mismatch: []string{testWoooosh, testFooo, "o", testFo, testBoooooosh, testBsh, testBush},
		},
		{
			name:  "regex-invalid",
			yaml:  `{"type":"regex","value":"b([iao]sh"}`,
			match: []string{testBish, testBash, testBosh},
			error: true,
		},
		{
			yaml:     `{"type":"contains","value":"mba"}`,
			match:    []string{"bimbaz", "mba", "bi mba z"},
			mismatch: []string{"bim-baz"},
		},
		{
			yaml: `{"type":"dateOlderThan","value":"0"}`,
			match: []string{strconv.Itoa(int(future.Unix())),
				future.Format("2006-01-02"),
				future.Format("2006/01/02"),
				future.Format("2006-01-02T15:04:05Z"),
				future.Format("2006-01-02 15:04:05.000 +0000 UTC"),
				future.Format(time.RFC3339Nano),
				future.Format(time.RFC3339),
			},
			mismatch: []string{"",
				strconv.Itoa(int(past.Unix())),
				past.Format("2006-01-02"),
				past.Format("2006/01/02"),
				past.Format("2006-01-02T15:04:05Z"),
				past.Format("2006-01-02 15:04:05.14 -0700 MST"),
				past.Format(time.RFC3339Nano),
				past.Format(time.RFC3339),
			},
		},
		{
			name: "dateOlderThan-invalid-input",
			yaml: `{"type":"dateOlderThan","value":"-360d4h"}`,
			match: []string{strconv.Itoa(int(future.Unix())),
				future.Format("2006-01-02"),
			},
			error: true,
		},
		{
			name: "dateOlderThan-invalid-filtered",
			yaml: `{"type":"dateOlderThan","value":"0"}`,
			match: []string{
				"31-12-2023",
			},
			error: true,
		},
		{
			name: "dateOlderThanNow",
			yaml: `{"type":"dateOlderThanNow","value":"0"}`,
			match: []string{
				past.Format(time.RFC3339),
			},
			mismatch: []string{
				future.Format(time.RFC3339),
			},
		},
		{
			name: "dateOlderThanNow2",
			yaml: `{"type": "dateOlderThanNow", "value": "-36h"}`, // -36 hours
			match: []string{
				past.Add(-13 * time.Hour).Format(time.RFC3339),
			},
			mismatch: []string{
				past.Format(time.RFC3339),   // -24 hours
				future.Format(time.RFC3339), // +24 hours
			},
		},
		{
			name: "dateOlderThanNow-invalid-input",
			yaml: `{"type":"dateOlderThanNow","value":"-360d4h"}`,
			match: []string{strconv.Itoa(int(future.Unix())),
				future.Format("2006-01-02"),
			},
			error: true,
		},
		{
			name: "dateOlderThanNow-invalid-filtered",
			yaml: `{"type":"dateOlderThanNow","value":"0"}`,
			match: []string{
				"31-12-2023",
			},
			error: true,
		},
		{
			name: "dateOlderThanNow-invalid-filtered2",
			yaml: `{"type":"dateOlderThanNow","value":"-34h"}`,
			mismatch: []string{
				"",
			},
			error: true,
		},
		{
			yaml:     `{"type":"prefix","value":"someprefix-"}`,
			match:    []string{"someprefix-1234", "someprefix-someprefix", "someprefix-asdafd"},
			mismatch: []string{"not-someprefix-1234", "not-someprefix-asfda"},
		},
		{
			yaml:     `{"type":"suffix","value":"-somesuffix"}`,
			match:    []string{"12345-somesuffix", "someprefix-somesuffix", "asdfdsa-somesuffix"},
			mismatch: []string{"1235-somesuffix-not", "asdf-not-somesuffix-not"},
		},
		{
			name:  "unknown-filter-type",
			yaml:  `{"type":"custom","value":"does-not-matter"}`,
			match: []string{"12345-somesuffix"},
			error: true,
		},
		{
			name:     "invert-truthy",
			yaml:     `{"type":"exact","value":"foo","invert":"true"}`,
			match:    []string{testFoo},
			mismatch: []string{testBar, testBaz},
		},
		{
			name:      "invert-bad-truthy-value",
			yaml:      `{"type":"exact","value":"foo","invert":"this-is-not-a-bool"}`,
			match:     []string{testFoo},
			mismatch:  []string{testBar, testBaz},
			yamlError: true,
		},
		{
			name:     "invert-true",
			yaml:     `{"type":"exact","value":"foo","invert":true}`,
			match:    []string{testFoo},
			mismatch: []string{testBar, testBaz},
		},
		{
			name:     "not-in",
			yaml:     `{"type":"NotIn","values":["foo","bar"]}`,
			match:    []string{testBaz, "qux"},
			mismatch: []string{testFoo, testBar},
		},
		{
			name:     "in",
			yaml:     `{"type":"In","values":["foo","bar"]}`,
			match:    []string{testFoo, testBar},
			mismatch: []string{testBaz, "qux"},
		},
		{
			name:     "no-type",
			yaml:     `{"value":"foo"}`,
			match:    []string{testFoo},
			mismatch: []string{testFo, testFooo, "o", testFo},
		},
	}

	for _, tc := range cases {
		t.Run(tc.yaml, func(t *testing.T) {
			var f filter.Filter

			err := yaml.Unmarshal([]byte(tc.yaml), &f)
			if err != nil {
				if tc.yamlError {
					assert.Error(t, err)
					return
				}

				t.Fatal(err)
			}

			for _, o := range tc.match {
				match, err := f.Match(o)
				if err != nil {
					if tc.error {
						assert.Error(t, err, "received expected error")
						continue
					}

					t.Fatal(err)
				}

				if !match {
					t.Fatalf("'%v' should filtered", o)
				}
			}

			for _, o := range tc.mismatch {
				match, err := f.Match(o)
				if err != nil {
					t.Fatal(err)
				}

				if match {
					t.Fatalf("'%v' should not filtered", o)
				}
			}
		})
	}
}

func TestFilter_Merge(t *testing.T) {
	// Create two Filters objects
	f1 := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
		},
	}
	f2 := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp2, Type: filter.Glob, Value: testValueTwo},
		},
		testResource2: []filter.Filter{
			{Property: testProp3, Type: filter.Regex, Value: testValueThree},
		},
	}

	// Merge the two Filters objects
	f1.Merge(f2)

	// Create the expected result
	expected := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
			{Property: testProp2, Type: filter.Glob, Value: testValueTwo},
		},
		testResource2: []filter.Filter{
			{Property: testProp3, Type: filter.Regex, Value: testValueThree},
		},
	}

	validateErr := expected.Validate()
	assert.NoError(t, validateErr)

	// Check if the result is as expected
	if !reflect.DeepEqual(f1, expected) {
		t.Errorf("Merge() = %v, want %v", f1, expected)
	}
}

func TestFilter_Append(t *testing.T) {
	// Create two Filters objects
	f1 := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
		},
	}
	f2 := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp2, Type: filter.Glob, Value: testValueTwo},
		},
		testResource2: []filter.Filter{
			{Property: testProp3, Type: filter.Regex, Value: testValueThree},
		},
	}

	// Append the two Filters objects
	f1.Append(f2)

	// Create the expected result
	expected := filter.Filters{
		testResource1: []filter.Filter{
			{Property: testProp1, Type: filter.Exact, Value: testValueOne},
			{Property: testProp2, Type: filter.Glob, Value: testValueTwo},
		},
		testResource2: []filter.Filter{
			{Property: testProp3, Type: filter.Regex, Value: testValueThree},
		},
	}

	validateErr := expected.Validate()
	assert.NoError(t, validateErr)

	// Check if the result is as expected
	if !reflect.DeepEqual(f1, expected) {
		t.Errorf("Merge() = %v, want %v", f1, expected)
	}
}

func TestFilter_EmptyType(t *testing.T) {
	f := filter.Filter{
		Property: "Name",
		Type:     "",
		Value:    "anything",
	}

	match, err := f.Match("anything")
	assert.NoError(t, err)
	assert.True(t, match)
}

func TestFilter_ValidateError(t *testing.T) {
	filters := filter.Filters{
		testResource1: []filter.Filter{
			{
				Property: "",
				Type:     filter.Empty,
				Value:    "",
			},
		},
	}
	err := filters.Validate()
	assert.Error(t, err)
}

// TestFilter_Invert tests the parsing of the filter and the invert property as both string and bool
func TestFilter_InvertParsing(t *testing.T) {
	cases := []struct {
		name   string
		yaml   string
		error  bool
		invert bool
	}{
		{
			name:   "invert-true-bool",
			yaml:   `{"type":"exact","value":"foo","invert":true}`,
			invert: true,
		},
		{
			name:   "invert-true-string",
			yaml:   `{"type":"exact","value":"foo","invert":"true"}`,
			invert: true,
		},
		{
			name:   "invert-false-bool",
			yaml:   `{"type":"exact","value":"foo","invert":false}`,
			invert: false,
		},
		{
			name:   "invert-false-string",
			yaml:   `{"type":"exact","value":"foo","invert":"false"}`,
			invert: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.yaml, func(t *testing.T) {
			var f filter.Filter

			err := yaml.Unmarshal([]byte(tc.yaml), &f)
			if err != nil {
				t.Fatal(err)
			}

			assert.Equal(t, tc.invert, f.Invert)
		})
	}
}
