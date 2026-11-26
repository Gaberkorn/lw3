package doublelinkedlist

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
	prev *node
	next *node
}

type DoubleLinkedList struct {
	head *node
	tail *node
	size int
}

func New() *DoubleLinkedList {
	return &DoubleLinkedList{}
}

func (l *DoubleLinkedList) PushHead(value string) {
	n := &node{data: value, next: l.head}
	if l.head != nil {
		l.head.prev = n
	} else {
		l.tail = n
	}
	l.head = n
	l.size++
}

func (l *DoubleLinkedList) PushTail(value string) {
	n := &node{data: value, prev: l.tail}
	if l.tail != nil {
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.size++
}

func (l *DoubleLinkedList) PushBefore(target, value string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}
	if cur == nil {
		return errors.New("target not found")
	}

	if cur == l.head {
		l.PushHead(value)
		return nil
	}

	n := &node{data: value, prev: cur.prev, next: cur}
	cur.prev.next = n
	cur.prev = n
	l.size++
	return nil
}

func (l *DoubleLinkedList) PushAfter(target, value string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}
	if cur == nil {
		return errors.New("target not found")
	}
	if cur == l.tail {
		l.PushTail(value)
		return nil
	}

	n := &node{data: value, prev: cur, next: cur.next}
	cur.next.prev = n
	cur.next = n
	l.size++
	return nil
}

func (l *DoubleLinkedList) DelHead(out *string) bool {
	if l.head == nil {
		return false
	}
	*out = l.head.data
	l.head = l.head.next
	if l.head != nil {
		l.head.prev = nil
	} else {
		l.tail = nil
	}
	l.size--
	return true
}

func (l *DoubleLinkedList) DelTail(out *string) bool {
	if l.tail == nil {
		return false
	}
	*out = l.tail.data
	l.tail = l.tail.prev
	if l.tail != nil {
		l.tail.next = nil
	} else {
		l.head = nil
	}
	l.size--
	return true
}

func (l *DoubleLinkedList) DelBefore(target string, out *string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}
	if cur == l.head {
		return errors.New("no element before")
	}

	del := cur.prev
	if del.prev == nil {
		l.head = cur
		cur.prev = nil
	} else {
		del.prev.next = cur
		cur.prev = del.prev
	}
	*out = del.data
	l.size--
	return nil
}

func (l *DoubleLinkedList) DelAfter(target string, out *string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}

	if cur == nil {
		return errors.New("target not found")
	}
	if cur.next == nil {
		return errors.New("no element after it")
	}

	del := cur.next
	cur.next = del.next
	if del.next != nil {
		del.next.prev = cur
	} else {
		l.tail = cur
	}
	*out = del.data
	l.size--
	return nil
}

func (l *DoubleLinkedList) DelValue(target string, out *string) error {
	cur := l.head
	for cur != nil && cur.data != target {
		cur = cur.next
	}
	if cur == nil {
		return errors.New("target not found")
	}

	if cur.prev != nil {
		cur.prev.next = cur.next
	} else {
		l.head = cur.next
	}
	if cur.next != nil {
		cur.next.prev = cur.prev
	} else {
		l.tail = cur.prev
	}
	*out = cur.data
	l.size--
	return nil
}

func (l *DoubleLinkedList) GetSize() int { return l.size }

func (l *DoubleLinkedList) Search(value string) bool {
	for cur := l.head; cur != nil; cur = cur.next {
		if cur.data == value {
			return true
		}
	}
	return false
}

func (l *DoubleLinkedList) GetHead(out *string) bool {
	if l.head == nil {
		return false
	}
	*out = l.head.data
	return true
}

func (l *DoubleLinkedList) GetTail(out *string) bool {
	if l.tail == nil {
		return false
	}
	*out = l.tail.data
	return true
}

func (l *DoubleLinkedList) IsEmpty() bool { return l.head == nil }

func (l *DoubleLinkedList) Print() {
	var sb strings.Builder
	for cur := l.head; cur != nil; cur = cur.next {
		sb.WriteString(cur.data)
		sb.WriteByte(' ')
	}
	fmt.Println(sb.String())
}

func (l *DoubleLinkedList) SaveToBinary(filename string) error {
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

func (l *DoubleLinkedList) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	l.head = nil
	l.tail = nil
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

func (l *DoubleLinkedList) SaveToFile(filename string) error {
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

func (l *DoubleLinkedList) LoadFromFile(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	for _, part := range strings.Fields(string(content)) {
		l.PushTail(part)
	}
	return nil
}