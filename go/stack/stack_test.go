package stack

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStack_IsInitiallyEmpty(t *testing.T) {
	s := New()
	assert.True(t, s.IsEmpty())
	assert.Equal(t, 0, s.GetSize())
}

func TestStack_PushOperation(t *testing.T) {
	s := New()
	s.Push("NSTU")
	s.Push("NETI")
	assert.False(t, s.IsEmpty())
	assert.Equal(t, 2, s.GetSize())
}

func TestStack_PopOperation(t *testing.T) {
	s := New()
	s.Push("1st")
	s.Push("2nd")

	var out string
	assert.True(t, s.Pop(&out))
	assert.Equal(t, "2nd", out)
	assert.True(t, s.Pop(&out))
	assert.Equal(t, "1st", out)

	assert.False(t, s.Pop(&out))
}

func TestStack_GetHead(t *testing.T) {
	s := New()
	s.Push("top")
	var out string
	assert.True(t, s.Get(&out))
	assert.Equal(t, "top", out)
	assert.Equal(t, 1, s.GetSize())
}

func TestStack_StackInBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_stack.bin")

	s := New()
	s.Push("1st_word")
	s.Push("2nd_word")
	require.NoError(t, s.SaveToBinary(path))

	s2 := New()
	require.NoError(t, s2.LoadFromBinary(path))

	assert.Equal(t, 2, s2.GetSize())
	var out string
	s2.Pop(&out)
	assert.Equal(t, "2nd_word", out)
	s2.Pop(&out)
	assert.Equal(t, "1st_word", out)
}

func TestStack_StackInFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_stack.txt")

	s := New()
	s.Push("1st_word")
	s.Push("2nd_word")
	require.NoError(t, s.SaveToFile(path))

	s2 := New()
	require.NoError(t, s2.LoadFromFile(path))

	assert.Equal(t, 2, s2.GetSize())
	var out string
	s2.Pop(&out)
	assert.Equal(t, "2nd_word", out)
	s2.Pop(&out)
	assert.Equal(t, "1st_word", out)
}

func TestStack_SaveToBinary_FileError(t *testing.T) {
	s := New()
	s.Push("x")
	err := s.SaveToBinary(filepath.Join(t.TempDir(), "no_such_dir", "f.bin"))
	assert.Error(t, err)
}

func TestStack_LoadFromBinary_FileError(t *testing.T) {
	s := New()
	assert.Error(t, s.LoadFromBinary(filepath.Join(t.TempDir(), "missing.bin")))
}

func TestStack_LoadFromBinary_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.bin")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	s := New()
	assert.NoError(t, s.LoadFromBinary(path))
	assert.Equal(t, 0, s.GetSize())
}

func TestStack_LoadFromBinary_Truncated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trunc.bin")
	require.NoError(t, os.WriteFile(path, []byte{1, 0, 0, 0, 5, 0, 0, 0, 'a'}, 0644))

	s := New()
	assert.Error(t, s.LoadFromBinary(path))
}

func TestStack_SaveToFile_FileError(t *testing.T) {
	s := New()
	s.Push("x")
	err := s.SaveToFile(filepath.Join(t.TempDir(), "no_such_dir", "f.txt"))
	assert.Error(t, err)
}

func TestStack_LoadFromFile_FileError(t *testing.T) {
	s := New()
	assert.Error(t, s.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")))
}

func TestStack_LoadFromFile_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	s := New()
	assert.NoError(t, s.LoadFromFile(path))
	assert.Equal(t, 0, s.GetSize())
}