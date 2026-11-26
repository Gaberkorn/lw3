package cuckoo

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type entry struct {
	key      string
	value    string
	occupied bool
}

type CuckooTable struct {
	table1    []entry
	table2    []entry
	capacity  int
	size      int
	kickLimit int
}

func New(cap int) *CuckooTable {
	return &CuckooTable{
		table1:    make([]entry, cap),
		table2:    make([]entry, cap),
		capacity:  cap,
		kickLimit: 20,
	}
}

func (c *CuckooTable) hash1(key string) int {
	var h uint
	for _, b := range []byte(key) {
		h = (h*31 + uint(b)) % uint(c.capacity)
	}
	return int(h)
}

func (c *CuckooTable) hash2(key string) int {
	var h uint
	for _, b := range []byte(key) {
		h = (h*37 + uint(b)) % uint(c.capacity)
	}
	return int(h)
}

func (c *CuckooTable) insertHelper(key, value string) bool {
	curKey, curVal := key, value
	for i := 0; i < c.kickLimit; i++ {
		idx1 := c.hash1(curKey)
		if !c.table1[idx1].occupied {
			c.table1[idx1] = entry{key: curKey, value: curVal, occupied: true}
			return true
		}
		evicted := c.table1[idx1]
		c.table1[idx1] = entry{key: curKey, value: curVal, occupied: true}
		curKey, curVal = evicted.key, evicted.value

		idx2 := c.hash2(curKey)
		if !c.table2[idx2].occupied {
			c.table2[idx2] = entry{key: curKey, value: curVal, occupied: true}
			return true
		}
		evicted2 := c.table2[idx2]
		c.table2[idx2] = entry{key: curKey, value: curVal, occupied: true}
		curKey, curVal = evicted2.key, evicted2.value
	}
	return false
}

func (c *CuckooTable) rehash() {
	old1 := c.table1
	old2 := c.table2
	c.capacity *= 2
	c.table1 = make([]entry, c.capacity)
	c.table2 = make([]entry, c.capacity)
	c.size = 0

	for _, e := range old1 {
		if e.occupied {
			c.Add(e.key, e.value)
		}
	}
	for _, e := range old2 {
		if e.occupied {
			c.Add(e.key, e.value)
		}
	}
}

func (c *CuckooTable) Add(key, value string) {
	idx1 := c.hash1(key)
	if c.table1[idx1].occupied && c.table1[idx1].key == key {
		c.table1[idx1].value = value
		return
	}
	idx2 := c.hash2(key)
	if c.table2[idx2].occupied && c.table2[idx2].key == key {
		c.table2[idx2].value = value
		return
	}

	if !c.insertHelper(key, value) {
		c.rehash()
		c.Add(key, value)
		return
	}
	c.size++
}

func (c *CuckooTable) Get(key string, out *string) bool {
	idx1 := c.hash1(key)
	if c.table1[idx1].occupied && c.table1[idx1].key == key {
		*out = c.table1[idx1].value
		return true
	}
	idx2 := c.hash2(key)
	if c.table2[idx2].occupied && c.table2[idx2].key == key {
		*out = c.table2[idx2].value
		return true
	}
	return false
}

func (c *CuckooTable) Del(key string) bool {
	idx1 := c.hash1(key)
	if c.table1[idx1].occupied && c.table1[idx1].key == key {
		c.table1[idx1] = entry{}
		c.size--
		return true
	}
	idx2 := c.hash2(key)
	if c.table2[idx2].occupied && c.table2[idx2].key == key {
		c.table2[idx2] = entry{}
		c.size--
		return true
	}
	return false
}

func (c *CuckooTable) Contains(key string) bool {
	var dummy string
	return c.Get(key, &dummy)
}

func (c *CuckooTable) IsEmpty() bool { return c.size == 0 }
func (c *CuckooTable) GetSize() int  { return c.size }

func (c *CuckooTable) Print() {
	for i, e := range c.table1 {
		if e.occupied {
			fmt.Printf("T1[%d] %s : %s\n", i, e.key, e.value)
		}
	}
	for i, e := range c.table2 {
		if e.occupied {
			fmt.Printf("T2[%d] %s : %s\n", i, e.key, e.value)
		}
	}
}

func (c *CuckooTable) SaveToBinary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, int32(c.size)); err != nil {
		return err
	}

	writeEntry := func(e entry) error {
		if err := binary.Write(file, binary.LittleEndian, int32(len(e.key))); err != nil {
			return err
		}
		if _, err := file.WriteString(e.key); err != nil {
			return err
		}
		if err := binary.Write(file, binary.LittleEndian, int32(len(e.value))); err != nil {
			return err
		}
		if _, err := file.WriteString(e.value); err != nil {
			return err
		}
		return nil
	}

	for _, e := range c.table1 {
		if e.occupied {
			if err := writeEntry(e); err != nil {
				return err
			}
		}
	}
	for _, e := range c.table2 {
		if e.occupied {
			if err := writeEntry(e); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *CuckooTable) LoadFromBinary(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	c.table1 = make([]entry, c.capacity)
	c.table2 = make([]entry, c.capacity)
	c.size = 0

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
		c.Add(string(kbuf), string(vbuf))
	}
	return nil
}

func (c *CuckooTable) SaveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	defer w.Flush()

	if _, err := fmt.Fprintf(w, "%d\n", c.size); err != nil {
		return err
	}

	writeEntry := func(e entry) error {
		if _, err := fmt.Fprintf(w, "%d %s\n", len(e.key), e.key); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%d %s\n", len(e.value), e.value); err != nil {
			return err
		}
		return nil
	}

	for _, e := range c.table1 {
		if e.occupied {
			if err := writeEntry(e); err != nil {
				return err
			}
		}
	}
	for _, e := range c.table2 {
		if e.occupied {
			if err := writeEntry(e); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *CuckooTable) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	c.table1 = make([]entry, c.capacity)
	c.table2 = make([]entry, c.capacity)
	c.size = 0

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

		c.Add(k, v)
	}
	return nil
}