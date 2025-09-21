package mapper

import (
	"testing"

	"github.com/matryer/is"
)

func TestKeys(t *testing.T) {
	is := is.New(t)
	type M struct {
		A string
		b int32
	}

	res := New(M{}, "*").Columns()
	is.Equal(res, []string{"a"})
}

func TestValues(t *testing.T) {
	is := is.New(t)
	type M struct {
		A string
		b int32
	}

	m := new(M)
	vs := New(M{}, "*").Addrs(m)
	a := vs[0]
	as, ok := a.(*string)
	is.True(ok)
	*as = "yolo"
	is.Equal(m.A, "yolo")
}

func TestTag(t *testing.T) {
	is := is.New(t)
	type M struct {
		A string `mapper:"b"`
	}

	dut := New(M{}, "*")
	is.Equal(dut.Columns(), []string{"b"})
}

func TestDefaultFieldMapper(t *testing.T) {
	is := is.New(t)
	type M struct {
		A  string
		Ab string
	}

	dut := New(M{}, "*")
	is.Equal(dut.Columns(), []string{"a", "ab"})
}

func TestMapperDuplicate(t *testing.T) {
	is := is.New(t)
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
		} else {
			is.Equal(r.(string), "Field b is mapped more than once")
		}
	}()
	type M struct {
		A string `mapper:"b"`
		B string
	}

	New(M{}, "*")
}

func TestMapperWithKey(t *testing.T) {
	is := is.New(t)

	type M struct {
		A        string `blah:"d_84"`
		B        string `blah:"b"`
		HomeAway string
		GoodBye  string `blah:"good_bye"`
		D        string `blah:"1"`
		E        string `blah:"42"`
	}

	mapper := NewWithKey(M{}, "blah", "*")

	is.Equal(mapper.Columns(), []string{"d_84", "b", "homeaway", "good_bye", "1", "42"})
}

func TestMapperSubset(t *testing.T) {
	is := is.New(t)
	type M struct {
		A string
		B string
	}

	dut := New(M{}, "a")
	is.Equal(dut.Columns(), []string{"a"})
}

func TestMapperUnknownField(t *testing.T) {
	is := is.New(t)
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
		} else {
			is.Equal(r.(string), "Some fields are missing from target: c")
		}
	}()
	type M struct {
		A string
		B string
	}

	New(M{}, "a", "c")
}
