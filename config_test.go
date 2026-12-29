package config_test

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"reflect"
	"testing"

	"github.com/andreiavrammsd/config"
	"github.com/andreiavrammsd/config/testdata"
)

const testdataFile string = "testdata/.env"

func TestFromBytesIntoMap(t *testing.T) {
	actual := map[string]string{"KEEP": "yes", "HOST": "old"}
	input := []byte("HOST=localhost\nADDRESS=http://$HOST\nEMPTY=\n")

	if err := config.New().FromBytes(actual, input); err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{"KEEP": "yes", "HOST": "localhost", "ADDRESS": "http://localhost", "EMPTY": ""}
	if !maps.Equal(actual, expected) {
		t.Errorf("got %v, want %v", actual, expected)
	}
}

func TestFromFileIntoMapPointer(t *testing.T) {
	var actual map[string]string
	if err := config.New().FromFile(&actual, testdataFile, "testdata/.env2"); err != nil {
		t.Fatal(err)
	}

	if actual["MONGO_OTHER"] != "1" || actual["AAA"] != "BBB" {
		t.Errorf("expected interpolated and merged values, got %v", actual)
	}

	alias := actual
	if err := config.New().FromBytes(&actual, []byte("AAA=updated")); err != nil {
		t.Fatal(err)
	}

	if alias["AAA"] != "updated" || actual["MONGO_OTHER"] != "1" {
		t.Error("expected an existing map to be updated in place")
	}
}

func TestInvalidMapTargets(t *testing.T) {
	var uninitialized map[string]string
	var missing *map[string]string

	for _, target := range []any{uninitialized, missing, map[string]int{}} {
		if err := config.New().FromBytes(target, nil); !errors.Is(err, config.ErrInvalidConfigType) {
			t.Errorf("expected invalid config type for %T, got %v", target, err)
		}
	}
}

func TestFromFileWithDefaultFile(t *testing.T) {
	// Temporarily switch to testdata directory to read .env by default
	cwd, _ := os.Getwd() //nolint:errcheck
	os.Chdir("testdata") //nolint:errcheck

	defer func() {
		os.Chdir(cwd) //nolint:errcheck
	}()

	expected := testdata.GetExpectedOutput()

	actual := testdata.Config{}
	if err := config.New().FromFile(&actual); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromFileWithCustomFiles(t *testing.T) {
	expected := testdata.EnvFile{
		AAA:    "BBB",
		Config: testdata.GetExpectedOutput(),
	}

	actual := testdata.EnvFile{}
	if err := config.New().FromFile(&actual, "testdata/.env", "testdata/.env2"); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func assertMissingFile(t *testing.T, err error, path string) {
	t.Helper()

	var fileErr *os.PathError
	if !errors.Is(err, os.ErrNotExist) || !errors.As(err, &fileErr) || fileErr.Path != path || fileErr.Op != "open" {
		t.Fatalf("expected a missing file error opening %q, got %v", path, err)
	}
}

func TestFromFileWithOneMissingFile(t *testing.T) {
	var vars map[string]string
	for _, target := range []any{&testdata.EnvFile{}, &vars} {
		err := config.New().FromFile(target, "somefile")
		assertMissingFile(t, err, "somefile")
	}

	if vars != nil {
		t.Error("failed read initialized the map")
	}
}

func TestFromFileWithMultipleFilesWhenOneIsMissing(t *testing.T) {
	vars := map[string]string{"A": "original"}
	for _, target := range []any{&testdata.EnvFile{}, vars} {
		err := config.New().FromFile(target, testdataFile, "someotherfile", "testdata/.env2")
		assertMissingFile(t, err, "someotherfile")
	}

	if !maps.Equal(vars, map[string]string{"A": "original"}) {
		t.Errorf("failed read modified the map: %v", vars)
	}
}

func TestFromBytes(t *testing.T) {
	input := testdata.ReadInputFile(testdataFile)
	expected := testdata.GetExpectedOutput()

	actual := testdata.Config{}
	if err := config.New().FromBytes(&actual, input); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromBytesWithNilInput(t *testing.T) {
	err := config.New().FromBytes(&struct{}{}, nil)
	if err != nil {
		t.Fatal("error not expected")
	}
}

func TestFromJSON(t *testing.T) {
	jsonString := testdata.ReadInputFile("testdata/env.json")
	expected := testdata.GetExpectedJSONOutput()

	var input json.RawMessage
	if err := json.Unmarshal(jsonString, &input); err != nil {
		panic(err)
	}

	actual := testdata.Config{}
	if err := config.New().FromJSON(&actual, input); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromJSONWithNilInput(t *testing.T) {
	err := config.New().FromJSON(&struct{}{}, nil)

	if err == nil {
		t.Fatal("error expected")
	}

	if err.Error() != "unexpected end of JSON input" {
		t.Fatal("incorrect error message:", err)
	}
}

func TestFromJSONWithInvalidInput(t *testing.T) {
	input := json.RawMessage(`invalid json`)

	err := config.New().FromJSON(&struct{}{}, input)

	if err == nil {
		t.Fatal("error expected")
	}

	if err.Error() != "invalid character 'i' looking for beginning of value" {
		t.Fatal("incorrect error:", err)
	}
}

func TestWithNilConfigType(t *testing.T) {
	err := config.New().FromFile(nil)

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}

func TestWithValueConfigType(t *testing.T) {
	err := config.New().FromEnv(struct{}{})

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}

func TestWithNonStructConfigType(t *testing.T) {
	var i int
	err := config.New().FromBytes(&i, nil) // nil bytes?

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}

func TestFromJSONWithInvalidConfigType(t *testing.T) {
	var i int
	err := config.New().FromJSON(&i, nil)

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}
