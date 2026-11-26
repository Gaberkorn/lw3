package linkedlist

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLinkedList_IsEmptyInitially(t *testing.T) {
	l := New()
	assert.True(t, l.IsEmpty())
	assert.Equal(t, 0, l.GetSize())

	var out string
	assert.False(t, l.DelHead(&out))
	assert.False(t, l.DelTail(&out))
	assert.Error(t, l.DelValue("false", &out))
	assert.False(t, l.GetHead(&out))
	assert.False(t, l.GetTail(&out))
	assert.False(t, l.Search("wrong"))

	l.Print()
}

func TestLinkedList_PushOperations(t *testing.T) {
	l := New()
	l.PushHead("1st")
	l.PushTail("4th")
	require.NoError(t, l.PushBefore("4th", "2nd"))
	require.NoError(t, l.PushAfter("2nd", "3rd"))

	assert.Equal(t, 4, l.GetSize())

	var out string
	assert.True(t, l.GetHead(&out))
	assert.Equal(t, "1st", out)
	assert.True(t, l.GetTail(&out))
	assert.Equal(t, "4th", out)
	assert.True(t, l.Search("2nd"))
	assert.True(t, l.Search("3rd"))

	assert.Error(t, l.PushAfter("999", "6th"))
	assert.Error(t, l.PushBefore("999", "7th"))

	require.NoError(t, l.PushBefore("1st", "zero"))
	assert.True(t, l.GetHead(&out))
	assert.Equal(t, "zero", out)
}

func TestLinkedList_DelOperations(t *testing.T) {
	l := New()
	l.PushTail("1")
	l.PushTail("2")
	l.PushTail("3")
	l.PushTail("4")
	l.PushTail("5")
	l.PushTail("6")

	var out string
	assert.True(t, l.DelHead(&out))
	assert.Equal(t, "1", out)
	assert.True(t, l.DelTail(&out))
	assert.Equal(t, "6", out)
	require.NoError(t, l.DelBefore("5", &out))
	assert.Equal(t, "4", out)
	require.NoError(t, l.DelAfter("2", &out))
	assert.Equal(t, "3", out)
	require.NoError(t, l.DelValue("5", &out))
	assert.Equal(t, "5", out)
	require.NoError(t, l.DelValue("2", &out))
	assert.Equal(t, "2", out)
	assert.True(t, l.IsEmpty())

	l.PushTail("1st_error")
	l.PushTail("2nd_error")
	assert.Error(t, l.DelBefore("1st_error", &out))
	assert.Error(t, l.DelAfter("2nd_error", &out))

	assert.Error(t, l.DelBefore("not_exist", &out))
	assert.Error(t, l.DelAfter("not_exist", &out))

	l.DelTail(&out)
	assert.True(t, l.DelTail(&out))
	assert.Equal(t, "1st_error", out)

	l.PushTail("a")
	l.PushTail("b")
	require.NoError(t, l.DelBefore("b", &out))
	assert.Equal(t, "a", out)

	l.PushHead("a")
	l.PushTail("c")
	require.NoError(t, l.DelValue("b", &out))
	assert.Equal(t, "b", out)
}

func TestLinkedList_LinkedListInBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_flist.bin")

	l := New()
	l.PushTail("X")
	l.PushTail("Y")
	require.NoError(t, l.SaveToBinary(path))

	l2 := New()
	require.NoError(t, l2.LoadFromBinary(path))

	assert.Equal(t, 2, l2.GetSize())
	assert.True(t, l2.Search("X"))
	assert.True(t, l2.Search("Y"))
}

func TestLinkedList_LinkedListInFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_flist.txt")

	l := New()
	l.PushTail("A")
	l.PushTail("B")
	require.NoError(t, l.SaveToFile(path))

	l2 := New()
	require.NoError(t, l2.LoadFromFile(path))

	assert.Equal(t, 2, l2.GetSize())
	assert.True(t, l2.Search("A"))
	assert.True(t, l2.Search("B"))
}