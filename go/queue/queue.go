package queue

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

type node struct {
	data string
	next *node
}

type Queue struct {
	head *node
	tail *node
	size int
}

func New() *Queue {
	return &Queue{}
}

func (q *Queue) Push(value string) {
	n := &node{data: value}
	if q.tail != nil {
		q.tail.next = n
	} else {
		q.head = n
	}
	q.tail = n
	q.size++
}

func (q *Queue) Pop(out *string) bool {
	if q.head == nil {
		return false
	}
	*out = q.head.data
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	q.size--
	return true
}

func (q *Queue) Get(out *string) bool {
	if q.head == nil {
		return false
	}
	*out = q.head.data
	return true
}

func (q *Queue) IsEmpty() bool { return q.head == nil }
func (q *Queue) GetSize() int  { return q.size }

func (q *Queue) Print() {
	var sb strings.Builder
	for cur := q.head; cur != nil; cur = cur.next {
		sb.WriteString(cur.data)
		sb.WriteByte(' ')
	}
	fmt.Println(sb.String())
}

func (q *Queue) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int64(q.size)); err != nil {
		return err
	}

	for cur := q.head; cur != nil; cur = cur.next {
		if err := binary.Write(file, binary.LittleEndian, int64(len(cur.data))); err != nil {
			return err
		}
		if _, err := file.WriteString(cur.data); err != nil {
			return err
		}
	}
	return nil
}

func (q *Queue) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	q.head = nil
	q.tail = nil
	q.size = 0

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
		q.Push(string(buf))
	}
	return nil
}

func (q *Queue) SaveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var sb strings.Builder
	for cur := q.head; cur != nil; cur = cur.next {
		sb.WriteString(cur.data)
		sb.WriteByte(' ')
	}
	_, err = file.WriteString(sb.String())
	return err
}

func (q *Queue) LoadFromFile(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	for _, part := range strings.Fields(string(content)) {
		q.Push(part)
	}
	return nil
}