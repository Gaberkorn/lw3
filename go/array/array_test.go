// go mod init array
// go get github.com/stretchr/testify
// go test -coverprofile=coverage.out -covermode=atomic ./...
// go tool cover -html=coverage.out -o coverage.html
package array

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArray_IsEmptyInitially(t *testing.T) {
	a := New()
	assert.True(t, a.IsEmpty())
	assert.Equal(t, 0, a.GetSize())
	assert.Equal(t, 4, a.GetCapacity())

	var out string
	assert.False(t, a.Get(0, &out))
}

func TestArray_PushOperation(t *testing.T) {
	a := New()
	a.Push("111")
	a.Push("222")
	assert.False(t, a.IsEmpty())
	assert.Equal(t, 2, a.GetSize())

	var out string
	assert.True(t, a.Get(0, &out))
	assert.Equal(t, "111", out)
	assert.True(t, a.Get(1, &out))
	assert.Equal(t, "222", out)
}

func TestArray_IncreasingSize(t *testing.T) {
	a := New()
	a.Push("1")
	a.Push("2")
	a.Push("3")
	a.Push("4")
	assert.Equal(t, 4, a.GetCapacity())

	a.Push("5")
	assert.Equal(t, 5, a.GetSize())
	assert.Equal(t, 8, a.GetCapacity())

	a.Push("6")
	a.Push("7")
	a.Push("8")
	err := a.PushAt("9", 8)
	require.NoError(t, err)
	assert.Equal(t, 9, a.GetSize())
	assert.Equal(t, 16, a.GetCapacity())
}

func TestArray_InsertOperation(t *testing.T) {
	a := New()
	err := a.PushAt("throw", 1)
	assert.Error(t, err)

	a.Push("a")
	a.Push("s")
	err = a.PushAt("b", 1)
	require.NoError(t, err)
	assert.Equal(t, 3, a.GetSize())

	var out string
	a.Get(1, &out)
	assert.Equal(t, "b", out)
}

func TestArray_ReplaceOperation(t *testing.T) {
	a := New()
	a.Push("neti")
	err := a.Set(0, "nstu")
	require.NoError(t, err)

	var out string
	a.Get(0, &out)
	assert.Equal(t, "nstu", out)

	err = a.Set(999, "throw")
	assert.Error(t, err)
}

func TestArray_DeleteOperation(t *testing.T) {
	a := New()
	a.Push("fst")
	err := a.PushAt("odd", 1)
	require.NoError(t, err)
	a.Push("snd")

	var out string
	assert.True(t, a.Del(1, &out))
	assert.Equal(t, "odd", out)
	assert.Equal(t, 2, a.GetSize())
	assert.False(t, a.Del(-1, &out))
}

func TestArray_ArrayInBinary(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "test_array.bin")

	a := New()
	a.Push("testline1")
	a.Push("testline2")
	err := a.PushAt("testline3", 2)
	require.NoError(t, err)
	require.NoError(t, a.SaveToBinary(binPath))

	a2 := New()
	require.NoError(t, a2.LoadFromBinary(binPath))

	var out string
	assert.True(t, a2.Get(0, &out))
	assert.Equal(t, "testline1", out)
	assert.True(t, a2.Get(1, &out))
	assert.Equal(t, "testline2", out)
	assert.True(t, a2.Get(2, &out))
	assert.Equal(t, "testline3", out)
	assert.Equal(t, 3, a2.GetSize())
}

func TestArray_ArrayInFile(t *testing.T) {
	dir := t.TempDir()
	txtPath := filepath.Join(dir, "test_array.txt")

	a := New()
	err := a.PushAt("testline1", 0)
	require.NoError(t, err)
	a.Push("testline2")
	err = a.PushAt("testline3", 2)
	require.NoError(t, err)
	require.NoError(t, a.SaveToFile(txtPath))

	a2 := New()
	require.NoError(t, a2.LoadFromFile(txtPath))

	var out string
	assert.True(t, a2.Get(0, &out))
	assert.Equal(t, "testline1", out)
	assert.True(t, a2.Get(1, &out))
	assert.Equal(t, "testline2", out)
	assert.True(t, a2.Get(2, &out))
	assert.Equal(t, "testline3", out)
	assert.Equal(t, 3, a2.GetSize())
}

func TestMain(m *testing.M) {
	code := m.Run()
	os.Exit(code)
}