package queue

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueue_IsInitiallyEmpty(t *testing.T) {
	q := New()
	assert.True(t, q.IsEmpty())
	assert.Equal(t, 0, q.GetSize())

	var out string
	assert.False(t, q.Pop(&out))
	assert.False(t, q.Get(&out))

	q.Print()
}

func TestQueue_PushOperation(t *testing.T) {
	q := New()
	q.Push("NSTU")
	q.Push("NETI")
	assert.False(t, q.IsEmpty())
	assert.Equal(t, 2, q.GetSize())

	var out string
	assert.True(t, q.Get(&out))
	assert.Equal(t, "NSTU", out)
}

func TestQueue_PopOperation(t *testing.T) {
	q := New()
	q.Push("1st")
	q.Push("2nd")

	var out string
	assert.True(t, q.Pop(&out))
	assert.Equal(t, "1st", out)
	assert.True(t, q.Pop(&out))
	assert.Equal(t, "2nd", out)
	assert.False(t, q.Pop(&out))
	assert.True(t, q.IsEmpty())
}

func TestQueue_PushAfterPop(t *testing.T) {
	q := New()
	q.Push("a")
	q.Push("b")

	var out string
	assert.True(t, q.Pop(&out))
	assert.Equal(t, "a", out)

	q.Push("c")
	assert.Equal(t, 2, q.GetSize())
	assert.True(t, q.Pop(&out))
	assert.Equal(t, "b", out)
	assert.True(t, q.Pop(&out))
	assert.Equal(t, "c", out)
	assert.True(t, q.IsEmpty())
}

func TestQueue_QueueInBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_queue.bin")

	q := New()
	q.Push("1st_word")
	q.Push("2nd_word")
	require.NoError(t, q.SaveToBinary(path))

	q2 := New()
	require.NoError(t, q2.LoadFromBinary(path))

	assert.Equal(t, 2, q2.GetSize())
	var out string
	q2.Pop(&out)
	assert.Equal(t, "1st_word", out)
	q2.Pop(&out)
	assert.Equal(t, "2nd_word", out)
	assert.True(t, q2.IsEmpty())
}

func TestQueue_QueueInFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_queue.txt")

	q := New()
	q.Push("1st_word")
	q.Push("2nd_word")
	require.NoError(t, q.SaveToFile(path))

	q2 := New()
	require.NoError(t, q2.LoadFromFile(path))

	assert.Equal(t, 2, q2.GetSize())
	var out string
	q2.Pop(&out)
	assert.Equal(t, "1st_word", out)
	q2.Pop(&out)
	assert.Equal(t, "2nd_word", out)
	assert.True(t, q2.IsEmpty())
}

func TestQueue_SaveToBinary_FileError(t *testing.T) {
	q := New()
	q.Push("x")
	err := q.SaveToBinary(filepath.Join(t.TempDir(), "no_such_dir", "f.bin"))
	assert.Error(t, err)
}

func TestQueue_LoadFromBinary_FileError(t *testing.T) {
	q := New()
	assert.Error(t, q.LoadFromBinary(filepath.Join(t.TempDir(), "missing.bin")))
}

func TestQueue_LoadFromBinary_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.bin")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	q := New()
	assert.NoError(t, q.LoadFromBinary(path))
	assert.Equal(t, 0, q.GetSize())
}

func TestQueue_LoadFromBinary_Truncated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trunc.bin")
	require.NoError(t, os.WriteFile(path, []byte{1, 0, 0, 0, 5, 0, 0, 0, 'a'}, 0644))

	q := New()
	assert.Error(t, q.LoadFromBinary(path))
}

func TestQueue_SaveToFile_FileError(t *testing.T) {
	q := New()
	q.Push("x")
	err := q.SaveToFile(filepath.Join(t.TempDir(), "no_such_dir", "f.txt"))
	assert.Error(t, err)
}

func TestQueue_LoadFromFile_FileError(t *testing.T) {
	q := New()
	assert.Error(t, q.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")))
}

func TestQueue_LoadFromFile_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	require.NoError(t, os.WriteFile(path, []byte{}, 0644))

	q := New()
	assert.NoError(t, q.LoadFromFile(path))
	assert.Equal(t, 0, q.GetSize())
}

func TestQueue_LoadFromFile_WithContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.txt")
	require.NoError(t, os.WriteFile(path, []byte("alpha beta gamma"), 0644))

	q := New()
	require.NoError(t, q.LoadFromFile(path))
	assert.Equal(t, 3, q.GetSize())

	var out string
	q.Pop(&out)
	assert.Equal(t, "alpha", out)
	q.Pop(&out)
	assert.Equal(t, "beta", out)
	q.Pop(&out)
	assert.Equal(t, "gamma", out)
}