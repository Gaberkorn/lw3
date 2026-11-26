package stack

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"strings"
)

type node struct {
	data string
	next *node
}

type Stack struct {
	head *node
	size int
}

func New() *Stack {
	return &Stack{}
}

func (s *Stack) Push(value string) {
	s.head = &node{data: value, next: s.head}
	s.size++
}

func (s *Stack) Pop(out *string) bool {
	if s.head == nil {
		return false
	}
	*out = s.head.data
	s.head = s.head.next
	s.size--
	return true
}

func (s *Stack) Get(out *string) bool {
	if s.head == nil {
		return false
	}
	*out = s.head.data
	return true
}

func (s *Stack) IsEmpty() bool { return s.head == nil }
func (s *Stack) GetSize() int  { return s.size }

func (s *Stack) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int32(s.size)); err != nil {
		return err
	}

	for cur := s.head; cur != nil; cur = cur.next {
		if err := binary.Write(file, binary.LittleEndian, int32(len(cur.data))); err != nil {
			return err
		}
		if _, err := file.WriteString(cur.data); err != nil {
			return err
		}
	}
	return nil
}

func (s *Stack) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	s.head = nil
	s.size = 0

	var newSize int32
	if err := binary.Read(file, binary.LittleEndian, &newSize); err != nil {
		return nil
	}

	temp := make([]string, 0, newSize)
	for i := int32(0); i < newSize; i++ {
		var length int32
		if err := binary.Read(file, binary.LittleEndian, &length); err != nil {
			return err
		}
		buf := make([]byte, length)
		if _, err := io.ReadFull(file, buf); err != nil {
			return err
		}
		temp = append(temp, string(buf))
	}

	for i := len(temp) - 1; i >= 0; i-- {
		s.Push(temp[i])
	}
	return nil
}

func (s *Stack) SaveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var sb strings.Builder
	for cur := s.head; cur != nil; cur = cur.next {
		sb.WriteString(cur.data)
		sb.WriteByte(' ')
	}
	_, err = file.WriteString(sb.String())
	return err
}

func (s *Stack) LoadFromFile(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	var tempHead *node
	for _, part := range strings.Fields(string(content)) {
		tempHead = &node{data: part, next: tempHead}
	}

	for tempHead != nil {
		popNode := tempHead
		tempHead = tempHead.next

		popNode.next = s.head
		s.head = popNode
		s.size++
	}
	return nil
}

var _ = errors.New