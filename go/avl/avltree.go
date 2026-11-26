package avltree

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type treeNode struct {
	data   int
	height int
	left   *treeNode
	right  *treeNode
}

func newTreeNode(val int) *treeNode {
	return &treeNode{data: val, height: 1}
}

type AVLTree struct {
	root *treeNode
	size int
}

func New() *AVLTree {
	return &AVLTree{}
}

func (t *AVLTree) clear(node *treeNode) {
	if node == nil {
		return
	}
	t.clear(node.left)
	t.clear(node.right)
	node.left = nil
	node.right = nil
}

func height(node *treeNode) int {
	if node == nil {
		return 0
	}
	return node.height
}

func updateHeight(node *treeNode) {
	if node != nil {
		lh := height(node.left)
		rh := height(node.right)
		if lh > rh {
			node.height = 1 + lh
		} else {
			node.height = 1 + rh
		}
	}
}

func balanceFactor(node *treeNode) int {
	if node == nil {
		return 0
	}
	return height(node.left) - height(node.right)
}

func rotateRight(y *treeNode) *treeNode {
	x := y.left
	b := x.right
	x.right = y
	y.left = b
	updateHeight(y)
	updateHeight(x)
	return x
}

func rotateLeft(x *treeNode) *treeNode {
	y := x.right
	b := y.left
	y.left = x
	x.right = b
	updateHeight(x)
	updateHeight(y)
	return y
}

func balance(node *treeNode) *treeNode {
	if node == nil {
		return nil
	}
	updateHeight(node)
	bf := balanceFactor(node)

	if bf > 1 && balanceFactor(node.left) >= 0 {
		return rotateRight(node)
	}
	if bf > 1 && balanceFactor(node.left) < 0 {
		node.left = rotateLeft(node.left)
		return rotateRight(node)
	}
	if bf < -1 && balanceFactor(node.right) <= 0 {
		return rotateLeft(node)
	}
	if bf < -1 && balanceFactor(node.right) > 0 {
		node.right = rotateRight(node.right)
		return rotateLeft(node)
	}
	return node
}

func insertNode(node *treeNode, value int) *treeNode {
	if node == nil {
		return newTreeNode(value)
	}
	if value < node.data {
		node.left = insertNode(node.left, value)
	} else if value > node.data {
		node.right = insertNode(node.right, value)
	} else {
		return node
	}
	return balance(node)
}

func (t *AVLTree) Insert(value int) {
	if t.Search(value) {
		return
	}
	t.root = insertNode(t.root, value)
	t.size++
}

func (t *AVLTree) Search(value int) bool {
	cur := t.root
	for cur != nil {
		if value == cur.data {
			return true
		}
		if value < cur.data {
			cur = cur.left
		} else {
			cur = cur.right
		}
	}
	return false
}

func findMin(node *treeNode) *treeNode {
	for node.left != nil {
		node = node.left
	}
	return node
}

func deleteNode(node *treeNode, value int, out *int, deleted *bool) *treeNode {
	if node == nil {
		return nil
	}
	if value < node.data {
		node.left = deleteNode(node.left, value, out, deleted)
	} else if value > node.data {
		node.right = deleteNode(node.right, value, out, deleted)
	} else {
		if !*deleted {
			*out = node.data
			*deleted = true
		}
		if node.left == nil || node.right == nil {
			var child *treeNode
			if node.left != nil {
				child = node.left
			} else {
				child = node.right
			}
			if child == nil {
				return nil
			}
			return child
		}
		successor := findMin(node.right)
		node.data = successor.data
		node.right = deleteNode(node.right, successor.data, out, deleted)
	}
	return balance(node)
}

func (t *AVLTree) Del(value int, out *int) bool {
	deleted := false
	t.root = deleteNode(t.root, value, out, &deleted)
	if deleted {
		t.size--
	}
	return deleted
}

func bfs(node *treeNode) {
	if node == nil {
		return
	}
	queue := []*treeNode{node}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		fmt.Printf("%d ", cur.data)
		if cur.left != nil {
			queue = append(queue, cur.left)
		}
		if cur.right != nil {
			queue = append(queue, cur.right)
		}
	}
}

func inorder(node *treeNode) {
	if node == nil {
		return
	}
	inorder(node.left)
	fmt.Printf("%d ", node.data)
	inorder(node.right)
}

func preorder(node *treeNode) {
	if node == nil {
		return
	}
	fmt.Printf("%d ", node.data)
	preorder(node.left)
	preorder(node.right)
}

func postorder(node *treeNode) {
	if node == nil {
		return
	}
	postorder(node.left)
	postorder(node.right)
	fmt.Printf("%d ", node.data)
}

func (t *AVLTree) PrintInorder() {
	inorder(t.root)
	fmt.Println()
}

func (t *AVLTree) PrintPreorder() {
	preorder(t.root)
	fmt.Println()
}

func (t *AVLTree) PrintPostorder() {
	postorder(t.root)
	fmt.Println()
}

func (t *AVLTree) PrintBFS() {
	if t.root == nil {
		fmt.Println()
		return
	}
	bfs(t.root)
	fmt.Println()
}

func (t *AVLTree) IsEmpty() bool { return t.root == nil }
func (t *AVLTree) GetSize() int  { return t.size }

func saveNode(node *treeNode, file *os.File) error {
	if node == nil {
		return nil
	}
	if err := binary.Write(file, binary.LittleEndian, int32(node.data)); err != nil {
		return err
	}
	if err := saveNode(node.left, file); err != nil {
		return err
	}
	return saveNode(node.right, file)
}

func (t *AVLTree) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int32(t.size)); err != nil {
		return err
	}
	return saveNode(t.root, file)
}

func (t *AVLTree) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	t.clear(t.root)
	t.root = nil
	t.size = 0

	var newSize int32
	if err := binary.Read(file, binary.LittleEndian, &newSize); err != nil {
		return nil
	}

	for i := int32(0); i < newSize; i++ {
		var val int32
		if err := binary.Read(file, binary.LittleEndian, &val); err != nil {
			return err
		}
		t.Insert(int(val))
	}
	return nil
}

func writeTreeToStr(node *treeNode, sb *strings.Builder) {
	if node == nil {
		sb.WriteString("# ")
		return
	}
	sb.WriteString(strconv.Itoa(node.data))
	sb.WriteByte(' ')
	writeTreeToStr(node.left, sb)
	writeTreeToStr(node.right, sb)
}

func (t *AVLTree) SaveToFile(filename string) error {
	if t.IsEmpty() {
		return errors.New("tree is empty")
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var sb strings.Builder
	writeTreeToStr(t.root, &sb)
	_, err = file.WriteString(sb.String())
	return err
}

func (t *AVLTree) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	for _, token := range strings.Fields(string(data)) {
		if token == "#" {
			continue
		}
		val, err := strconv.Atoi(token)
		if err != nil {
			return errors.New("can't insert non-integer")
		}
		t.Insert(val)
	}
	return nil
}