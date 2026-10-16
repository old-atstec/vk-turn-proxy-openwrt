package main

// The COFF object (PE/COFF spec, "Resource Directory Table" and "COFF
// Relocations"): no optional header, one section .rsrc, one symbol for it.
// The resource tree is three levels — type, ID, language — and its leaves
// are data entries whose OffsetToData is an RVA: the object holds the
// offset in the section and an IMAGE_REL_AMD64_ADDR32NB relocation against
// the section's symbol, which the linker turns into the RVA in the exe. The
// timestamp is 0: the same icon, the same bytes.

import (
	"bytes"
	"encoding/binary"
)

type icon struct {
	size int
	png  []byte
}

const (
	rtIcon      = 3
	rtGroupIcon = 14
	langEnUS    = 0x0409
	subdir      = 0x80000000

	machineAMD64 = 0x8664
	relAddr32NB  = 3          // IMAGE_REL_AMD64_ADDR32NB
	scnFlags     = 0x40000040 // IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ
)

func rsrcObject(icons []icon) []byte {
	n := len(icons)
	// The leaves, in order: the icons (IDs 1..n), then the group (ID 1).
	group := groupIcon(icons)
	leaves := make([][]byte, 0, n+1)
	for _, ic := range icons {
		leaves = append(leaves, ic.png)
	}
	leaves = append(leaves, group)

	const dirHdr, dirEnt, dataEnt = 16, 8, 16
	root := 0
	iconDir := root + dirHdr + 2*dirEnt
	groupDir := iconDir + dirHdr + n*dirEnt
	langDirs := groupDir + dirHdr + dirEnt // n+1 of them, one entry each
	dataEntries := langDirs + (n+1)*(dirHdr+dirEnt)
	data := align(dataEntries+(n+1)*dataEnt, 8)

	var sec bytes.Buffer
	le := func(v any) { _ = binary.Write(&sec, binary.LittleEndian, v) }
	dir := func(ids int) {
		le(uint32(0))
		le(uint32(0))
		le(uint16(0))
		le(uint16(0))
		le(uint16(0))
		le(uint16(ids))
	}
	entry := func(id, off uint32) { le(id); le(off) }

	dir(2)
	entry(rtIcon, uint32(iconDir)|subdir)
	entry(rtGroupIcon, uint32(groupDir)|subdir)
	dir(n)
	for i := 0; i < n; i++ {
		entry(uint32(i+1), uint32(langDirs+i*(dirHdr+dirEnt))|subdir)
	}
	dir(1)
	entry(1, uint32(langDirs+n*(dirHdr+dirEnt))|subdir)
	for i := 0; i <= n; i++ {
		dir(1)
		entry(langEnUS, uint32(dataEntries+i*dataEnt))
	}
	var relocs []uint32 // where the RVAs are, in the section
	off := data
	for _, l := range leaves {
		relocs = append(relocs, uint32(sec.Len()))
		le(uint32(off)) // the offset; the relocation makes it an RVA
		le(uint32(len(l)))
		le(uint32(0)) // code page
		le(uint32(0))
		off = align(off+len(l), 8)
	}
	for _, l := range leaves {
		sec.Write(make([]byte, align(sec.Len(), 8)-sec.Len()))
		sec.Write(l)
	}
	raw := sec.Bytes()

	const fileHdr, secHdr, relocSize = 20, 40, 10
	rawAt := fileHdr + secHdr
	relocAt := rawAt + len(raw)
	symAt := relocAt + len(relocs)*relocSize

	var obj bytes.Buffer
	w := func(v any) { _ = binary.Write(&obj, binary.LittleEndian, v) }
	// The file header.
	w(uint16(machineAMD64))
	w(uint16(1)) // sections
	w(uint32(0)) // timestamp
	w(uint32(symAt))
	w(uint32(1)) // symbols
	w(uint16(0)) // no optional header
	w(uint16(0))
	// The section header.
	obj.WriteString(".rsrc\x00\x00\x00")
	w(uint32(0)) // virtual size
	w(uint32(0)) // virtual address
	w(uint32(len(raw)))
	w(uint32(rawAt))
	w(uint32(relocAt))
	w(uint32(0)) // line numbers
	w(uint16(len(relocs)))
	w(uint16(0))
	w(uint32(scnFlags))
	obj.Write(raw)
	for _, r := range relocs {
		w(r)         // where
		w(uint32(0)) // the symbol: the section's
		w(uint16(relAddr32NB))
	}
	// The symbol table: .rsrc, static, section 1; then an empty string table.
	obj.WriteString(".rsrc\x00\x00\x00")
	w(uint32(0))
	w(int16(1))
	w(uint16(0))
	w(uint8(3)) // IMAGE_SYM_CLASS_STATIC
	w(uint8(0))
	w(uint32(4))
	return obj.Bytes()
}

// groupIcon is GRPICONDIR: the icons by size, each naming its RT_ICON ID.
func groupIcon(icons []icon) []byte {
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	w(uint16(0))
	w(uint16(1)) // icons, not cursors
	w(uint16(len(icons)))
	for i, ic := range icons {
		dim := uint8(ic.size)
		if ic.size >= 256 {
			dim = 0 // 0 means 256
		}
		w(dim)
		w(dim)
		w(uint8(0)) // colours: not a palette
		w(uint8(0))
		w(uint16(1))  // planes
		w(uint16(32)) // bits per pixel
		w(uint32(len(ic.png)))
		w(uint16(i + 1))
	}
	return b.Bytes()
}

func align(n, a int) int { return (n + a - 1) / a * a }
