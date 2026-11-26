package avltree

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAVLTree_IsInitiallyEmpty(t *testing.T) {
	tree := New()
	var out int
	assert.True(t, tree.IsEmpty())
	assert.Equal(t, 0, tree.GetSize())
	assert.False(t, tree.Search(10))
	assert.False(t, tree.Del(10, &out))

	tree.PrintInorder()
	tree.PrintPreorder()
	tree.PrintPostorder()
}

func TestAVLTree_InsertionOperationLLRotation(t *testing.T) {
	tree := New()
	tree.Insert(50)
	tree.Insert(30)
	tree.Insert(70)
	tree.Insert(20)
	tree.PrintBFS()
	assert.Equal(t, 4, tree.GetSize())

	tree.Insert(10)
	tree.PrintBFS()
	assert.Equal(t, 5, tree.GetSize())
}

func TestAVLTree_InsertionOperationRRRotation(t *testing.T) {
	tree := New()
	tree.Insert(30)
	tree.Insert(20)
	tree.Insert(50)
	tree.Insert(10)
	tree.Insert(40)
	tree.Insert(70)
	tree.Insert(80)
	tree.Insert(90)
	assert.Equal(t, 8, tree.GetSize())
}

func TestAVLTree_InsertionOperationLRRotation(t *testing.T) {
	tree := New()
	tree.Insert(50)
	tree.Insert(20)
	tree.Insert(70)
	tree.Insert(10)
	tree.Insert(30)
	tree.Insert(40)
	assert.Equal(t, 6, tree.GetSize())
}

func TestAVLTree_InsertionOperationRLRotation(t *testing.T) {
	tree := New()
	tree.Insert(30)
	tree.Insert(20)
	tree.Insert(50)
	tree.Insert(40)
	tree.Insert(80)
	tree.Insert(35)
	assert.Equal(t, 6, tree.GetSize())
}

func TestAVLTree_DelOperation(t *testing.T) {
	tree := New()
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(15)
	tree.Insert(2)
	tree.Insert(7)

	var out int
	assert.True(t, tree.Del(2, &out))
	assert.Equal(t, 2, out)

	assert.True(t, tree.Del(5, &out))
	assert.Equal(t, 5, out)

	assert.True(t, tree.Del(10, &out))
	assert.Equal(t, 10, out)

	assert.False(t, tree.Del(99, &out))

	tree.Del(7, &out)
	tree.Del(15, &out)
	assert.True(t, tree.IsEmpty())
}

func TestAVLTree_DuplicateNodes(t *testing.T) {
	tree := New()
	tree.Insert(1)
	tree.Insert(1)
	assert.Equal(t, 1, tree.GetSize())
}

func TestAVLTree_AVLTreeInBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_avl.bin")

	tree := New()
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(15)
	require.NoError(t, tree.SaveToBinary(path))

	tree2 := New()
	require.NoError(t, tree2.LoadFromBinary(path))

	assert.Equal(t, 3, tree2.GetSize())
	assert.True(t, tree2.Search(10))
	assert.True(t, tree2.Search(5))
	assert.False(t, tree2.Search(99))
}

func TestAVLTree_AVLTreeInFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test_avl.txt")

	tree := New()
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(15)
	tree.PrintInorder()
	tree.PrintPostorder()
	tree.PrintPreorder()

	require.NoError(t, tree.SaveToFile(path))

	tree2 := New()
	require.NoError(t, tree2.LoadFromFile(path))

	assert.Equal(t, 3, tree2.GetSize())
	assert.True(t, tree2.Search(10))
	assert.True(t, tree2.Search(5))
	assert.False(t, tree2.Search(99))
}