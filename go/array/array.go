package array

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Array struct {
	data     []string
	size     int
	capacity int
}

func New() *Array {
	return &Array{
		capacity: 4,
		data:     make([]string, 4),
	}
}

func (a *Array) increaseSize() {
	newCap := a.capacity * 2
	newData := make([]string, newCap)
	copy(newData, a.data[:a.size])
	a.data = newData
	a.capacity = newCap
}

func (a *Array) Push(value string) {
	if a.size == a.capacity {
		a.increaseSize()
	}
	a.data[a.size] = value
	a.size++
}

func (a *Array) PushAt(value string, index int) error {
	if index < 0 || index > a.size {
		return errors.New("index out of bounds")
	}

	if a.size == a.capacity {
		a.increaseSize()
	}

	copy(a.data[index+1:a.size+1], a.data[index:a.size])
	a.data[index] = value
	a.size++
	return nil
}

func (a *Array) Get(index int, out *string) bool {
	if index < 0 || index >= a.size {
		return false
	}
	*out = a.data[index]
	return true
}

func (a *Array) Set(index int, value string) error {
	if index < 0 || index >= a.size {
		return errors.New("index out of bounds")
	}
	a.data[index] = value
	return nil
}

func (a *Array) Del(index int, out *string) bool {
	if index < 0 || index >= a.size {
		return false
	}
	*out = a.data[index]
	copy(a.data[index:], a.data[index+1:a.size])
	a.data[a.size-1] = ""
	a.size--
	return true
}

func (a *Array) IsEmpty() bool   { return a.size == 0 }
func (a *Array) GetSize() int    { return a.size }
func (a *Array) GetCapacity() int { return a.capacity }

func (a *Array) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int64(a.size)); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, int64(a.capacity)); err != nil {
		return err
	}

	for i := 0; i < a.size; i++ {
		s := a.data[i]
		if err := binary.Write(file, binary.LittleEndian, int64(len(s))); err != nil {
			return err
		}
		if _, err := file.WriteString(s); err != nil {
			return err
		}
	}
	return nil
}

func (a *Array) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var size, capacity int64
	if err := binary.Read(file, binary.LittleEndian, &size); err != nil {
		return err
	}
	if err := binary.Read(file, binary.LittleEndian, &capacity); err != nil {
		return err
	}

	a.size = int(size)
	a.capacity = int(capacity)
	a.data = make([]string, a.capacity)

	for i := 0; i < a.size; i++ {
		var length int64
		if err := binary.Read(file, binary.LittleEndian, &length); err != nil {
			return err
		}
		buf := make([]byte, length)
		if _, err := io.ReadFull(file, buf); err != nil {
			return err
		}
		a.data[i] = string(buf)
	}
	return nil
}

func (a *Array) SaveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var sb strings.Builder
	for i := 0; i < a.size; i++ {
		sb.WriteString(a.data[i])
		sb.WriteByte(' ')
	}
	for i := 0; i < a.capacity-a.size; i++ {
		sb.WriteString("# ")
	}
	_, err = file.WriteString(sb.String())
	return err
}

func (a *Array) LoadFromFile(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	parts := strings.Fields(string(content))
	for _, part := range parts {
		if part == "#" {
			break
		}
		a.Push(part)
	}
	return nil
}

var _ = fmt.Sprintf