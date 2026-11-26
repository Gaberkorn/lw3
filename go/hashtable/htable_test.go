package htable

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTable_IsInitiallyEmpty(t *testing.T) {
	ht := New(10)
	var out string
	assert.True(t, ht.IsEmpty())
	assert.Equal(t, 0, ht.GetSize())
	assert.False(t, ht.Get("INIT", &out))
	assert.False(t, ht.Del("INIT"))
	assert.False(t, ht.Contains("INIT"))
	ht.Print()
}

func TestHTable_AddOperation(t *testing.T) {
	ht := New(10)
	ht.Add("1st", "10")
	ht.Add("2nd", "20")

	assert.Equal(t, 2, ht.GetSize())

	var out string
	assert.True(t, ht.Get("1st", &out))
	assert.Equal(t, "10", out)
	assert.True(t, ht.Contains("2nd"))
	assert.False(t, ht.Contains("not_there"))
}

func TestHTable_UpdateKey(t *testing.T) {
	ht := New(10)
	ht.Add("key", "10")
	ht.Add("key", "100")

	assert.Equal(t, 1, ht.GetSize())

	var out string
	ht.Get("key", &out)
	assert.Equal(t, "100", out)
}

func TestHTable_DelOperation(t *testing.T) {
	ht := New(10)
	ht.Add("1st", "10")
	ht.Add("2nd", "20")

	assert.True(t, ht.Del("1st"))
	assert.Equal(t, 1, ht.GetSize())
	assert.False(t, ht.Contains("1st"))

	assert.True(t, ht.Del("2nd"))
	assert.True(t, ht.IsEmpty())
}

func TestHTable_HTSolveCollision(t *testing.T) {
	ht := New(10)
	ht.Add("XY", "1st")
	ht.Add("YX", "2nd")

	assert.Equal(t, 2, ht.GetSize())

	var out string
	assert.True(t, ht.Get("XY", &out))
	assert.Equal(t, "1st", out)
	assert.True(t, ht.Get("YX", &out))
	assert.Equal(t, "2nd", out)

	assert.True(t, ht.Del("XY"))
	assert.True(t, ht.Contains("YX"))
}

func TestHTable_HTInBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_ht.bin")

	ht := New(10)
	ht.Add("key1", "val1")
	ht.Add("key2", "val2")
	require.NoError(t, ht.SaveToBinary(path))

	ht2 := New(10)
	require.NoError(t, ht2.LoadFromBinary(path))

	assert.Equal(t, 2, ht2.GetSize())
	var out string
	ht2.Get("key1", &out)
	assert.Equal(t, "val1", out)
}

func TestHTable_HTInFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_ht.txt")

	ht := New(10)
	ht.Add("key1", "val1")
	ht.Add("key2", "val2")
	require.NoError(t, ht.SaveToFile(path))

	ht2 := New(10)
	require.NoError(t, ht2.LoadFromFile(path))

	assert.Equal(t, 2, ht2.GetSize())
	var out string
	ht2.Get("key1", &out)
	assert.Equal(t, "val1", out)
}

func TestHTable_SaveToBinary_FileError(t *testing.T) {
	ht := New(10)
	ht.Add("k", "v")
	err := ht.SaveToBinary(filepath.Join(t.TempDir(), "no_such_dir", "f.bin"))
	assert.Error(t, err)
}

func TestHTable_LoadFromBinary_FileError(t *testing.T) {
	ht := New(10)
	assert.Error(t, ht.LoadFromBinary(filepath.Join(t.TempDir(), "missing.bin")))
}

func TestHTable_LoadFromBinary_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.bin")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	ht := New(10)
	assert.NoError(t, ht.LoadFromBinary(path))
	assert.Equal(t, 0, ht.GetSize())
}

func TestHTable_LoadFromBinary_TruncatedKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trunc.bin")
	require.NoError(t, os.WriteFile(path, []byte{1, 0, 0, 0, 5, 0, 0, 0, 'a'}, 0644))

	ht := New(10)
	assert.Error(t, ht.LoadFromBinary(path))
}

func TestHTable_LoadFromBinary_TruncatedValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trunc2.bin")
	require.NoError(t, os.WriteFile(path, []byte{1, 0, 0, 0, 1, 0, 0, 0, 'k', 5, 0, 0, 0, 'v'}, 0644))

	ht := New(10)
	assert.Error(t, ht.LoadFromBinary(path))
}

func TestHTable_SaveToFile_FileError(t *testing.T) {
	ht := New(10)
	ht.Add("k", "v")
	err := ht.SaveToFile(filepath.Join(t.TempDir(), "no_such_dir", "f.txt"))
	assert.Error(t, err)
}

func TestHTable_LoadFromFile_FileError(t *testing.T) {
	ht := New(10)
	assert.Error(t, ht.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")))
}

func TestHTable_LoadFromFile_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	ht := New(10)
	assert.NoError(t, ht.LoadFromFile(path))
	assert.Equal(t, 0, ht.GetSize())
}

func TestHTable_LoadFromFile_BadSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.txt")
	require.NoError(t, os.WriteFile(path, []byte("garbage\n"), 0644))

	ht := New(10)
	assert.NoError(t, ht.LoadFromFile(path))
	assert.Equal(t, 0, ht.GetSize())
}

func TestHTable_LoadFromFile_InvalidKeyLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "badkey.txt")
	require.NoError(t, os.WriteFile(path, []byte("1\nonlykey\n"), 0644))

	ht := New(10)
	assert.Error(t, ht.LoadFromFile(path))
}

func TestHTable_LoadFromFile_InvalidValueLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "badval.txt")
	require.NoError(t, os.WriteFile(path, []byte("1\n2 ab\nonlyval\n"), 0644))

	ht := New(10)
	assert.Error(t, ht.LoadFromFile(path))
}