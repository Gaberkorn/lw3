package linkedlist

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type node struct {
	data string
	next *node
}

type LinkedList struct {
	head *node
	size int
}

func New() *LinkedList {
	return &LinkedList{}
}

func (l *LinkedList) PushHead(value string) {
	l.head = &node{data: value, next: l.head}
	l.size++
}

func (l *LinkedList) PushTail(value string) {
	newNode := &node{data: value}
	if l.head == nil {
		l.head = newNode
	} else {
		cur := l.head
		for cur.next != nil {
			cur = cur.next
		}
		cur.next = newNode
	}
	l.size++
}

func (l *LinkedList) PushBefore(target, value string) error {
	cur := l.head
	var prev *node

	for cur != nil && cur.data != target {
		prev = cur
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}

	newNode := &node{data: value, next: cur}
	if prev == nil {
		l.head = newNode
	} else {
		prev.next = newNode
	}
	l.size++
	return nil
}

func (l *LinkedList) PushAfter(target, value string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}

	newNode := &node{data: value, next: cur.next}
	cur.next = newNode
	l.size++
	return nil
}

func (l *LinkedList) DelHead(out *string) bool {
	if l.head == nil {
		return false
	}
	*out = l.head.data
	l.head = l.head.next
	l.size--
	return true
}

func (l *LinkedList) DelTail(out *string) bool {
	if l.head == nil {
		return false
	}

	if l.head.next == nil {
		*out = l.head.data
		l.head = nil
		l.size--
		return true
	}

	var prev *node
	cur := l.head
	for cur.next != nil {
		prev = cur
		cur = cur.next
	}
	*out = cur.data
	prev.next = nil
	l.size--
	return true
}

func (l *LinkedList) DelBefore(target string, out *string) error {
	cur := l.head
	var prev, prevPrev *node

	for cur != nil && cur.data != target {
		prevPrev = prev
		prev = cur
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}
	if cur == l.head {
		return errors.New("no element before")
	}

	if prev == l.head {
		l.head = cur
	} else {
		prevPrev.next = cur
	}
	*out = prev.data
	l.size--
	return nil
}

func (l *LinkedList) DelAfter(target string, out *string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}
	if cur.next == nil {
		return errors.New("no element after")
	}

	*out = cur.next.data
	cur.next = cur.next.next
	l.size--
	return nil
}

func (l *LinkedList) DelValue(target string, out *string) error {
	cur := l.head
	var prev *node

	for cur != nil && cur.data != target {
		prev = cur
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}

	if prev == nil {
		l.head = cur.next
	} else {
		prev.next = cur.next
	}
	*out = cur.data
	l.size--
	return nil
}

func (l *LinkedList) Search(value string) bool {
	for cur := l.head; cur != nil; cur = cur.next {
		if cur.data == value {
			return true
		}
	}
	return false
}

func (l *LinkedList) GetHead(out *string) bool {
	if l.head == nil {
		return false
	}
	*out = l.head.data
	return true
}

func (l *LinkedList) GetTail(out *string) bool {
	if l.head == nil {
		return false
	}
	cur := l.head
	for cur.next != nil {
		cur = cur.next
	}
	*out = cur.data
	return true
}

func (l *LinkedList) IsEmpty() bool { return l.head == nil }
func (l *LinkedList) GetSize() int  { return l.size }

func (l *LinkedList) Print() {
	var sb strings.Builder
	for cur := l.head; cur != nil; cur = cur.next {
		sb.WriteString(cur.data)
		sb.WriteByte(' ')
	}
	fmt.Println(sb.String())
}

func (l *LinkedList) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int64(l.size)); err != nil {
		return err
	}

	for cur := l.head; cur != nil; cur = cur.next {
		if err := binary.Write(file, binary.LittleEndian, int64(len(cur.data))); err != nil {
			return err
		}
		if _, err := file.WriteString(cur.data); err != nil {
			return err
		}
	}
	return nil
}

func (l *LinkedList) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	l.head = nil
	l.size = 0

	var newSize int64
	if err := binary.Read(file, binary.LittleEndian, &newSize); err != nil {
		return nil
	}

	for i := int64(0); i < newSize; i++ {
		var length int64
		if err := binary.Read(file, binary.LittleEndian, &length); err != nil {
			return err
		}
		buf := make([]byte, length)
		if _, err := io.ReadFull(file, buf); err != nil {
			return err
		}
		l.PushTail(string(buf))
	}
	return nil
}

func (l *LinkedList) SaveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var sb strings.Builder
	for cur := l.head; cur != nil; cur = cur.next {
		sb.WriteString(cur.data)
		sb.WriteByte(' ')
	}
	_, err = file.WriteString(sb.String())
	return err
}

func (l *LinkedList) LoadFromFile(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	for _, part := range strings.Fields(string(content)) {
		l.PushTail(part)
	}
	return nil
}