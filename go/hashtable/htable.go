package htable

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type hashNode struct {
	key   string
	value string
	next  *hashNode
}

type HTable struct {
	buckets  []*hashNode
	capacity int
	size     int
}

func New(cap int) *HTable {
	return &HTable{
		buckets:  make([]*hashNode, cap),
		capacity: cap,
	}
}

func (h *HTable) hashFunc(key string) int {
	var hash uint
	for _, c := range []byte(key) {
		hash = (hash + uint(c)) % uint(h.capacity)
	}
	return int(hash)
}

func (h *HTable) Add(key, value string) {
	idx := h.hashFunc(key)
	cur := h.buckets[idx]

	for cur != nil {
		if cur.key == key {
			cur.value = value
			return
		}
		cur = cur.next
	}

	newNode := &hashNode{key: key, value: value, next: h.buckets[idx]}
	h.buckets[idx] = newNode
	h.size++
}

func (h *HTable) Get(key string, out *string) bool {
	idx := h.hashFunc(key)
	cur := h.buckets[idx]

	for cur != nil {
		if cur.key == key {
			*out = cur.value
			return true
		}
		cur = cur.next
	}
	return false
}

func (h *HTable) Del(key string) bool {
	idx := h.hashFunc(key)
	cur := h.buckets[idx]
	var prev *hashNode

	for cur != nil {
		if cur.key == key {
			if prev == nil {
				h.buckets[idx] = cur.next
			} else {
				prev.next = cur.next
			}
			h.size--
			return true
		}
		prev = cur
		cur = cur.next
	}
	return false
}

func (h *HTable) Contains(key string) bool {
	var dummy string
	return h.Get(key, &dummy)
}

func (h *HTable) IsEmpty() bool { return h.size == 0 }
func (h *HTable) GetSize() int  { return h.size }

func (h *HTable) Print() {
	for i := 0; i < h.capacity; i++ {
		for cur := h.buckets[i]; cur != nil; cur = cur.next {
			fmt.Printf("[%d] %s : %s\n", i, cur.key, cur.value)
		}
	}
}

func (h *HTable) clear() {
	for i := 0; i < h.capacity; i++ {
		h.buckets[i] = nil
	}
	h.size = 0
}

func (h *HTable) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int32(h.size)); err != nil {
		return err
	}

	for i := 0; i < h.capacity; i++ {
		for cur := h.buckets[i]; cur != nil; cur = cur.next {
			if err := binary.Write(file, binary.LittleEndian, int32(len(cur.key))); err != nil {
				return err
			}
			if _, err := file.WriteString(cur.key); err != nil {
				return err
			}
			if err := binary.Write(file, binary.LittleEndian, int32(len(cur.value))); err != nil {
				return err
			}
			if _, err := file.WriteString(cur.value); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *HTable) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	h.clear()

	var newSize int32
	if err := binary.Read(file, binary.LittleEndian, &newSize); err != nil {
		return nil
	}

	for i := int32(0); i < newSize; i++ {
		var klen int32
		if err := binary.Read(file, binary.LittleEndian, &klen); err != nil {
			return err
		}
		kbuf := make([]byte, klen)
		if _, err := io.ReadFull(file, kbuf); err != nil {
			return err
		}

		var vlen int32
		if err := binary.Read(file, binary.LittleEndian, &vlen); err != nil {
			return err
		}
		vbuf := make([]byte, vlen)
		if _, err := io.ReadFull(file, vbuf); err != nil {
			return err
		}

		h.Add(string(kbuf), string(vbuf))
	}
	return nil
}

func (h *HTable) SaveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	defer w.Flush()

	if _, err := fmt.Fprintf(w, "%d\n", h.size); err != nil {
		return err
	}

	for i := 0; i < h.capacity; i++ {
		for cur := h.buckets[i]; cur != nil; cur = cur.next {
			if _, err := fmt.Fprintf(w, "%d %s\n", len(cur.key), cur.key); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "%d %s\n", len(cur.value), cur.value); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *HTable) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	h.clear()

	reader := bufio.NewReader(file)

	line, err := reader.ReadString('\n')
	if err != nil {
		return nil
	}
	newSize, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		return nil
	}

	for i := 0; i < newSize; i++ {
		klenLine, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		parts := strings.SplitN(strings.TrimRight(klenLine, "\n"), " ", 2)
		if len(parts) < 2 {
			return fmt.Errorf("invalid key line")
		}
		klen, _ := strconv.Atoi(parts[0])
		k := parts[1]
		if len(k) > klen {
			k = k[:klen]
		}

		vlenLine, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		vparts := strings.SplitN(strings.TrimRight(vlenLine, "\n"), " ", 2)
		if len(vparts) < 2 {
			return fmt.Errorf("invalid value line")
		}
		vlen, _ := strconv.Atoi(vparts[0])
		v := vparts[1]
		if len(v) > vlen {
			v = v[:vlen]
		}

		h.Add(k, v)
	}
	return nil
}