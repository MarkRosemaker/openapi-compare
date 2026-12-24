package schema

import (
	"encoding/json/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

// TestEqualAndSameShape compares the two properties of each case in testdata/cases.json, either way round.
func TestEqualAndSameShape(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}

	for name, c := range doc.Components.Schemas.ByIndex() {
		if c.Extensions == nil {
			continue // a schema the cases refer to
		}

		var want struct {
			Equal     bool `json:"x-equal"`
			SameShape bool `json:"x-same-shape"`
		}
		if err := json.Unmarshal(c.Extensions, &want); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		a, b := c.Properties["a"], c.Properties["b"]
		if a == nil || b == nil {
			t.Fatalf("%s: a case compares its properties a and b", name)
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, pair := range [][2]*openapi.Schema{{a, b}, {b, a}} {
				if got := Equal(pair[0], pair[1]); got != want.Equal {
					t.Errorf("Equal = %v, want %v", got, want.Equal)
				}

				if got := SameShape(pair[0], pair[1]); got != want.SameShape {
					t.Errorf("SameShape = %v, want %v", got, want.SameShape)
				}
			}
		})
	}
}

// TestEveryKeyword sets one field of a schema at a time, so a keyword that openapi gains and the comparisons do not
// know yet fails here.
func TestEveryKeyword(t *testing.T) {
	t.Parallel()

	ignored := map[string][]string{
		"Equal":     {"Example", "Examples"},
		"SameShape": {"Title", "Description", "Default", "Deprecated", "Example", "Examples"},
	}

	for _, f := range reflect.VisibleFields(reflect.TypeFor[openapi.Schema]()) {
		if !f.IsExported() {
			continue
		}

		s := &openapi.Schema{}
		reflect.ValueOf(s).Elem().FieldByIndex(f.Index).Set(nonZero(t, f.Type))

		for name, same := range map[string]func(a, b *openapi.Schema) bool{"Equal": Equal, "SameShape": SameShape} {
			if got, want := same(s, &openapi.Schema{}), slices.Contains(ignored[name], f.Name); got != want {
				t.Errorf("%s of a schema with %s and one without = %v, want %v", name, f.Name, got, want)
			}
		}
	}
}

// nonZero returns a value of typ that is not its zero value.
func nonZero(t *testing.T, typ reflect.Type) reflect.Value {
	t.Helper()

	v := reflect.New(typ).Elem()

	switch typ.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(typ.Elem()))
	case reflect.Slice:
		v.Set(reflect.MakeSlice(typ, 1, 1))
	case reflect.Map:
		v.Set(reflect.MakeMap(typ))
		v.SetMapIndex(reflect.New(typ.Key()).Elem(), reflect.New(typ.Elem()).Elem())
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Uint:
		v.SetUint(1)
	default:
		t.Fatalf("no value for %s", typ)
	}

	return v
}

// TestEqualAndSameShape_Nil: no schema is only the same as no schema, which a document cannot hold.
func TestEqualAndSameShape_Nil(t *testing.T) {
	t.Parallel()

	s := &openapi.Schema{Type: openapi.TypeString}

	if !Equal(nil, nil) || !SameShape(nil, nil) {
		t.Error("nil differs from nil")
	}

	if Equal(s, nil) || Equal(nil, s) || SameShape(s, nil) || SameShape(nil, s) {
		t.Error("a schema is the same as none")
	}
}
