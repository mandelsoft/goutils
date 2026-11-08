package general

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"slices"

	"github.com/gowebpki/jcs"
	"github.com/modern-go/reflect2"
)

func Optional[T any](args ...T) T {
	var zero T
	for _, e := range args {
		if !reflect2.IsNil(e) {
			return e
		}
	}
	return zero
}

// IsZero checks whether a value is zero: nil or a zero value.
// For values of interface types, the contained value is checked,
// so that typed nils (for example a nil pointer as error) and
// contained zero values (for example any(0)) are zero, too.
func IsZero(e any) bool {
	v := reflect.ValueOf(e)
	return !v.IsValid() || v.IsZero()
}

// OptionalNonZero returns the first non-zero
// element of the given list or the zero element.
// An element is zero, if it is nil or contains a zero
// value (see IsZero), this includes typed nils.
func OptionalNonZero[T any](args ...T) T {
	var zero T
	for _, e := range args {
		if !IsZero(e) {
			return e
		}
	}
	return zero
}

func OptionalDefaulted[T any](def T, args ...T) T {
	for _, e := range args {
		if !reflect2.IsNil(e) {
			return e
		}
	}
	return def
}

// OptionalNonZeroDefaulted returns the first non-zero
// argument, or, if no such element is found, the given, default
// value. Zero elements are determined like for OptionalNonZero.
func OptionalNonZeroDefaulted[T any](def T, args ...T) T {
	for _, e := range args {
		if !IsZero(e) {
			return e
		}
	}
	return def
}

// OptionalDefaultedBool checks all args for true. If no args are given
// the given default is returned.
func OptionalDefaultedBool(def bool, list ...bool) bool {
	if len(list) == 0 {
		return def
	}
	for _, e := range list {
		if e {
			return e
		}
	}
	return false
}

func HashData(d interface{}) string {
	if reflect2.IsNil(d) {
		return ""
	}
	var err error
	var data []byte
	switch b := d.(type) {
	case []byte:
		data = b
	case string:
		data = []byte(b)
	default:
		data, err = json.Marshal(d)
		if err != nil {
			panic(err)
		}
		data, err = jcs.Transform(data)
		if err != nil {
			panic(err)
		}
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func Cycle[T comparable](id T, stack ...T) []T {
	i := slices.Index(stack, id)
	if i < 0 {
		return nil
	}
	return append(slices.Clone(stack[i:]), id)
}

type description interface {
	Description() string
}
type getdescription interface {
	GetDescription() string
}
type getversion interface {
	GetVersion() string
}

func DescribeObject(o any) string {
	if d, ok := o.(getdescription); ok {
		return d.GetDescription()
	}
	if d, ok := o.(description); ok {
		return d.Description()
	}
	if d, ok := o.(getversion); ok {
		return d.GetVersion()
	}
	return "<no description>"
}

// Conditional is the tenary operator, BUT
// there is no conditional/lazy evaluation
// of the cases, because they are handled as arguments.
func Conditional[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
