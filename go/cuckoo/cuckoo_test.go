package cuckoo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCuckooTable_IsInitiallyEmpty(t *testing.T) {
	ct := New(5)
	var out string
	assert.True(t, ct.IsEmpty())
	assert.Equal(t, 0, ct.GetSize())
	assert.False(t, ct.Get("student", &out))
	assert.False(t, ct.Del("student"))
	assert.False(t, ct.Contains("student"))
	ct.Print()
}

func TestCuckooTable_AddOperationAndUpdate(t *testing.T) {
	ct := New(5)
	ct.Add("1st", "10")
	ct.Add("2nd", "20")
	assert.Equal(t, 2, ct.GetSize())

	var out string
	assert.True(t, ct.Get("1st", &out))
	assert.Equal(t, "10", out)
	assert.True(t, ct.Get("2nd", &out))
	assert.Equal(t, "20", out)

	ct.Add("1st", "99")
	ct.Get("1st", &out)
	assert.Equal(t, "99", out)
}

func TestCuckooTable_DelOperationAndRehash(t *testing.T) {
	ct := New(5)
	ct.Add("a", "1")
	ct.Add("b", "2")
	ct.Add("c", "3")

	assert.True(t, ct.Del("b"))
	assert.False(t, ct.Contains("b"))
	assert.True(t, ct.Contains("a"))
	assert.True(t, ct.Contains("c"))

	ct.Add("d", "4")
	ct.Add("e", "5")
	ct.Del("e")

	ct.Add("1", "one")
	ct.Add("2", "two")
	ct.Add("3", "three")
	ct.Add("4", "four")
	ct.Add("5", "five")
	ct.Add("6", "six")
	ct.Add("7", "seven")
	assert.True(t, ct.GetSize() > 5)
	var out string
	ct.Get("7", &out)
	assert.Equal(t, "seven", out)
}

func TestCuckooTable_CuckooInBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_cuckoo.bin")

	ct := New(5)
	ct.Add("key1", "val1")
	ct.Add("key2", "val2")
	require.NoError(t, ct.SaveToBinary(path))

	ct2 := New(5)
	require.NoError(t, ct2.LoadFromBinary(path))

	assert.Equal(t, 2, ct2.GetSize())
	var out string
	ct2.Get("key1", &out)
	assert.Equal(t, "val1", out)
}

func TestCuckooTable_CuckooInFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_cuckoo.txt")

	ct := New(5)
	ct.Add("key1", "val1")
	ct.Add("key2", "val2")
	require.NoError(t, ct.SaveToFile(path))

	ct2 := New(5)
	require.NoError(t, ct2.LoadFromFile(path))

	assert.Equal(t, 2, ct2.GetSize())
	var out string
	ct2.Get("key1", &out)
	assert.Equal(t, "val1", out)
}

func TestCuckooTable_SaveToBinary_FileError(t *testing.T) {
	ct := New(5)
	ct.Add("k", "v")
	dir := t.TempDir()
	err := ct.SaveToBinary(filepath.Join(dir, "no_such_dir", "file.bin"))
	assert.Error(t, err)
}

func TestCuckooTable_LoadFromBinary_FileError(t *testing.T) {
	ct := New(5)
	err := ct.LoadFromBinary(filepath.Join(t.TempDir(), "missing.bin"))
	assert.Error(t, err)
}

func TestCuckooTable_LoadFromBinary_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.bin")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	ct := New(5)
	assert.NoError(t, ct.LoadFromBinary(path))
	assert.Equal(t, 0, ct.GetSize())
}

func TestCuckooTable_LoadFromBinary_TruncatedData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "truncated.bin")
	require.NoError(t, os.WriteFile(path, []byte{2, 0, 0, 0, 5, 0, 0, 0, 'a'}, 0644))

	ct := New(5)
	assert.Error(t, ct.LoadFromBinary(path))
}

func TestCuckooTable_SaveToFile_FileError(t *testing.T) {
	ct := New(5)
	ct.Add("k", "v")
	err := ct.SaveToFile(filepath.Join(t.TempDir(), "no_such_dir", "f.txt"))
	assert.Error(t, err)
}

func TestCuckooTable_LoadFromFile_FileError(t *testing.T) {
	ct := New(5)
	assert.Error(t, ct.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")))
}

func TestCuckooTable_LoadFromFile_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	ct := New(5)
	assert.NoError(t, ct.LoadFromFile(path))
	assert.Equal(t, 0, ct.GetSize())
}

func TestCuckooTable_LoadFromFile_BadSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.txt")
	require.NoError(t, os.WriteFile(path, []byte("notanumber\n"), 0644))

	ct := New(5)
	assert.NoError(t, ct.LoadFromFile(path))
	assert.Equal(t, 0, ct.GetSize())
}

func TestCuckooTable_LoadFromFile_InvalidKeyLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "badkey.txt")
	require.NoError(t, os.WriteFile(path, []byte("1\nonlykey\n"), 0644))

	ct := New(5)
	assert.Error(t, ct.LoadFromFile(path))
}

func TestCuckooTable_LoadFromFile_InvalidValueLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "badval.txt")
	require.NoError(t, os.WriteFile(path, []byte("1\n3 abc\nonlyval\n"), 0644))

	ct := New(5)
	assert.Error(t, ct.LoadFromFile(path))
}