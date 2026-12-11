// Copyright (c) 2020 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package atomic

import (
	"encoding/json"
	"testing"
	"time"
)

type atomicJSONScalar[T comparable] interface {
	Load() T
	UnmarshalJSON([]byte) error
}

func testAtomicJSONScalar[T comparable](t *testing.T, initial T, makeAtomic func(T) atomicJSONScalar[T], nonzero, zero string) {
	t.Helper()
	cases := []struct {
		name  string
		input string
	}{
		{"null", "null"},
		{"whitespace_null", " \t\nnull\r\n "},
		{"normal_nonzero", nonzero},
		{"normal_zero", zero},
		{"wrong_type", "{}"},
		{"invalid_JSON", "{broken"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reference := initial
			if tc.name == "normal_nonzero" {
				var zeroValue T
				reference = zeroValue
			}
			atom := makeAtomic(reference)
			input := []byte(tc.input)
			referenceErr := json.Unmarshal(input, &reference)
			atomicErr := json.Unmarshal(input, atom)
			if (referenceErr == nil) != (atomicErr == nil) {
				t.Fatalf("error behavior differs from the primitive: atomic=%v primitive=%v", atomicErr, referenceErr)
			}
			if actual := atom.Load(); actual != reference {
				t.Fatalf("JSON %q changed the atomic value differently from the primitive: got %v, want %v", tc.input, actual, reference)
			}
		})
	}
}

func TestAtomicJSONCompatibility(t *testing.T) {
	t.Run("Bool", func(t *testing.T) {
		testAtomicJSONScalar(t, true, func(v bool) atomicJSONScalar[bool] { return NewBool(v) }, "true", "false")
	})
	t.Run("Duration", func(t *testing.T) {
		testAtomicJSONScalar(t, time.Second, func(v time.Duration) atomicJSONScalar[time.Duration] { return NewDuration(v) }, "123", "0")
	})
	t.Run("Float32", func(t *testing.T) {
		testAtomicJSONScalar(t, float32(1.25), func(v float32) atomicJSONScalar[float32] { return NewFloat32(v) }, "6.25", "0")
	})
	t.Run("Float64", func(t *testing.T) {
		testAtomicJSONScalar(t, float64(1.25), func(v float64) atomicJSONScalar[float64] { return NewFloat64(v) }, "6.25", "0")
	})
	t.Run("Int32", func(t *testing.T) {
		testAtomicJSONScalar(t, int32(42), func(v int32) atomicJSONScalar[int32] { return NewInt32(v) }, "17", "0")
	})
	t.Run("Int64", func(t *testing.T) {
		testAtomicJSONScalar(t, int64(42), func(v int64) atomicJSONScalar[int64] { return NewInt64(v) }, "17", "0")
	})
	t.Run("Uint32", func(t *testing.T) {
		testAtomicJSONScalar(t, uint32(42), func(v uint32) atomicJSONScalar[uint32] { return NewUint32(v) }, "17", "0")
	})
	t.Run("Uint64", func(t *testing.T) {
		testAtomicJSONScalar(t, uint64(42), func(v uint64) atomicJSONScalar[uint64] { return NewUint64(v) }, "17", "0")
	})
	t.Run("Uintptr", func(t *testing.T) {
		testAtomicJSONScalar(t, uintptr(42), func(v uintptr) atomicJSONScalar[uintptr] { return NewUintptr(v) }, "17", "0")
	})
}

func TestAtomicJSONUnchangedString(t *testing.T) {
	for _, input := range []string{"null", " \t\nnull\r\n "} {
		name := "null"
		if input != "null" {
			name = "whitespace_null"
		}
		t.Run("String/"+name, func(t *testing.T) {
			reference := "keep"
			atom := NewString(reference)
			if err := json.Unmarshal([]byte(input), &reference); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(input), atom); err != nil {
				t.Fatal(err)
			}
			if atom.Load() != reference {
				t.Fatalf("String null behavior changed: got %q, want %q", atom.Load(), reference)
			}
		})
	}
}
