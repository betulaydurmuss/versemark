package repo

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Hash is the name of an object.
type Hash [20]byte

func (h Hash) String() string { return hex.EncodeToString(h[:]) }

// Short is the abbreviated hash people read.
func (h Hash) Short() string { return h.String()[:7] }

// MarshalText writes the hash in hex.
func (h Hash) MarshalText() ([]byte, error) { return []byte(h.String()), nil }

// UnmarshalText reads what MarshalText writes.
func (h *Hash) UnmarshalText(b []byte) (err error) {
	*h, err = ParseHash(string(b))
	return err
}

// ParseHash reads 40 hex digits.
func ParseHash(s string) (Hash, error) {
	var h Hash
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != len(h) {
		return h, fmt.Errorf("%.50q is not an object name", s)
	}
	copy(h[:], b)
	return h, nil
}

// Limits on what is read into memory.
const (
	maxObject = 16 << 20
	maxChain  = 4096 // deltas on top of each other
)

var errMissing = errors.New("object is not there")

// Numbers of object types inside a pack.
const (
	offsetDelta = 6
	hashDelta   = 7
)

var typeNames = map[byte]string{1: "commit", 2: "tree", 3: "blob", 4: "tag"}

// objects reads the object folders of a repository.
type objects struct {
	dirs  []string
	packs []*pack
}

type pack struct {
	idx  []byte
	n    int
	file *os.File
}

// openObjects opens the packs of a folder and of the folders it borrows
// from.
func openObjects(dir string) (*objects, error) {
	o := &objects{}
	seen := map[string]bool{}
	todo := []string{dir}
	for len(todo) > 0 && len(seen) < 16 {
		d := filepath.Clean(todo[0])
		todo = todo[1:]
		if seen[d] {
			continue
		}
		seen[d] = true
		o.dirs = append(o.dirs, d)
		names, err := filepath.Glob(filepath.Join(d, "pack", "*.idx"))
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			p, err := openPack(name)
			if err != nil {
				o.close()
				return nil, err
			}
			o.packs = append(o.packs, p)
		}
		b, err := os.ReadFile(filepath.Join(d, "info", "alternates")) //nolint:gosec // part of the repository the user named
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
				continue
			}
			if !filepath.IsAbs(l) {
				l = filepath.Join(d, l)
			}
			todo = append(todo, l)
		}
	}
	return o, nil
}

func (o *objects) close() {
	for _, p := range o.packs {
		_ = p.file.Close()
	}
}

const (
	idxFanout = 8
	idxNames  = idxFanout + 256*4
)

func openPack(idxName string) (*pack, error) {
	idx, err := os.ReadFile(idxName) //nolint:gosec // part of the repository the user named
	if err != nil {
		return nil, err
	}
	if len(idx) < idxNames || !bytes.Equal(idx[:8], []byte("\xfftOc\x00\x00\x00\x02")) {
		return nil, fmt.Errorf("%s: only version 2 of pack indexes is known", filepath.Base(idxName))
	}
	p := &pack{idx: idx, n: int(binary.BigEndian.Uint32(idx[idxNames-4:]))}
	if len(idx) < idxNames+p.n*28+40 {
		return nil, fmt.Errorf("%s is cut short", filepath.Base(idxName))
	}
	p.file, err = os.Open(strings.TrimSuffix(idxName, ".idx") + ".pack") //nolint:gosec // the pack of that index
	return p, err
}

// find returns where an object starts in the pack.
func (p *pack) find(h Hash) (int64, bool) {
	fan := func(i int) int { return int(binary.BigEndian.Uint32(p.idx[idxFanout+4*i:])) }
	lo, hi := 0, min(fan(int(h[0])), p.n)
	if h[0] > 0 {
		lo = min(fan(int(h[0])-1), hi)
	}
	name := func(i int) []byte { return p.idx[idxNames+20*i:][:20] }
	i := lo + sort.Search(hi-lo, func(i int) bool { return bytes.Compare(name(lo+i), h[:]) >= 0 })
	if i >= hi || !bytes.Equal(name(i), h[:]) {
		return 0, false
	}
	at := int64(binary.BigEndian.Uint32(p.idx[idxNames+24*p.n+4*i:]))
	if at&(1<<31) == 0 {
		return at, true
	}
	far := idxNames + 28*p.n + 8*int(at&^(1<<31))
	if far+8 > len(p.idx)-40 {
		return 0, false
	}
	return int64(binary.BigEndian.Uint64(p.idx[far:]) &^ (1 << 63)), true //nolint:gosec // the top bit is cleared
}

// read returns the type and content of an object.
func (o *objects) read(h Hash) (string, []byte, error) { return o.get(h, 0) }

func (o *objects) get(h Hash, deep int) (string, []byte, error) {
	for _, p := range o.packs {
		if at, ok := p.find(h); ok {
			return o.packed(p, at, deep)
		}
	}
	s := h.String()
	for _, d := range o.dirs {
		f, err := os.Open(filepath.Join(d, s[:2], s[2:])) //nolint:gosec // made of hex digits
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", nil, err
		}
		defer f.Close()
		return loose(f)
	}
	return "", nil, errMissing
}

func loose(r io.Reader) (string, []byte, error) {
	b, err := inflate(r, -1)
	if err != nil {
		return "", nil, err
	}
	head, body, ok := bytes.Cut(b, []byte{0})
	kind, size, ok2 := strings.Cut(string(head), " ")
	if n, err := strconv.Atoi(size); !ok || !ok2 || err != nil || n != len(body) {
		return "", nil, errors.New("the object has no proper header")
	}
	return kind, body, nil
}

// inflate unpacks data; size is what it has to come to, -1 for unknown.
func inflate(r io.Reader, size int64) ([]byte, error) {
	z, err := zlib.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	b, err := io.ReadAll(io.LimitReader(z, maxObject+1))
	switch {
	case err != nil:
		return nil, err
	case len(b) > maxObject:
		return nil, errors.New("the object is larger than 16 MiB")
	case size >= 0 && int64(len(b)) != size:
		return nil, errors.New("the object has another size than it says")
	}
	return b, nil
}

// packed reads the object at an offset of a pack and what it is a delta of.
func (o *objects) packed(p *pack, at int64, deep int) (string, []byte, error) {
	if deep > maxChain {
		return "", nil, errors.New("deltas without end")
	}
	r := bufio.NewReader(io.NewSectionReader(p.file, at, 1<<62))
	c, err := r.ReadByte()
	if err != nil {
		return "", nil, err
	}
	kind, size := c>>4&7, int64(c&15)
	for shift := 4; c&0x80 != 0; shift += 7 {
		if c, err = r.ReadByte(); err != nil || shift > 32 {
			return "", nil, errors.New("the object has no proper size")
		}
		size |= int64(c&0x7f) << shift
	}
	var name string
	var base []byte
	switch kind {
	case offsetDelta:
		back, err := offset(r)
		if err != nil || back <= 0 || back >= at {
			return "", nil, errors.New("a delta points outside its pack")
		}
		name, base, err = o.packed(p, at-back, deep+1)
		if err != nil {
			return "", nil, err
		}
	case hashDelta:
		var h Hash
		if _, err := io.ReadFull(r, h[:]); err != nil {
			return "", nil, err
		}
		if name, base, err = o.get(h, deep+1); err != nil {
			return "", nil, err
		}
	default:
		if name = typeNames[kind]; name == "" {
			return "", nil, fmt.Errorf("there is no object type %d", kind)
		}
	}
	b, err := inflate(r, size)
	if err != nil {
		return "", nil, err
	}
	if base != nil {
		b, err = patch(base, b)
	}
	return name, b, err
}

func offset(r io.ByteReader) (int64, error) {
	c, err := r.ReadByte()
	n := int64(c & 0x7f)
	for err == nil && c&0x80 != 0 {
		if n > 1<<48 {
			return 0, errors.New("too far")
		}
		c, err = r.ReadByte()
		n = (n+1)<<7 | int64(c&0x7f)
	}
	return n, err
}

var errDelta = errors.New("a delta does not fit its base")

// patch builds an object from its base: copies of the base and new bytes.
func patch(base, d []byte) ([]byte, error) {
	from, n := binary.Uvarint(d)
	if n <= 0 || from != uint64(len(base)) {
		return nil, errDelta
	}
	d = d[n:]
	size, n := binary.Uvarint(d)
	if n <= 0 || size > maxObject {
		return nil, errDelta
	}
	d = d[n:]
	out := make([]byte, 0, size)
	for len(d) > 0 {
		c := d[0]
		d = d[1:]
		if c&0x80 == 0 {
			if c == 0 || int(c) > len(d) {
				return nil, errDelta
			}
			out = append(out, d[:c]...)
			d = d[c:]
		} else {
			var at, count int
			for i := range 7 {
				if c>>i&1 == 0 {
					continue
				}
				if len(d) == 0 {
					return nil, errDelta
				}
				if i < 4 {
					at |= int(d[0]) << (8 * i)
				} else {
					count |= int(d[0]) << (8 * (i - 4))
				}
				d = d[1:]
			}
			if count == 0 {
				count = 0x10000
			}
			if at+count > len(base) {
				return nil, errDelta
			}
			out = append(out, base[at:at+count]...)
		}
		if uint64(len(out)) > size {
			return nil, errDelta
		}
	}
	if uint64(len(out)) != size {
		return nil, errDelta
	}
	return out, nil
}
