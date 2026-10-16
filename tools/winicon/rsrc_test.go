package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"testing"

	"github.com/cacggghp/vk-turn-proxy/cmd/vkturn/art"
)

// The object reads back as COFF for amd64 with one .rsrc section, one
// ADDR32NB relocation per leaf, and the tree type → ID → language whose
// leaves hold exactly the icons and the group naming them.
func TestTheResourceObjectReadsBack(t *testing.T) {
	var icons []icon
	for _, n := range []int{16, 32, 256} {
		icons = append(icons, icon{size: n, png: art.PNG(n, art.Connected)})
	}
	obj := rsrcObject(icons)
	f, err := pe.NewFile(bytes.NewReader(obj))
	if err != nil {
		t.Fatal(err)
	}
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || len(f.Sections) != 1 || f.Sections[0].Name != ".rsrc" {
		t.Fatalf("machine %#x, sections %v", f.Machine, f.Sections)
	}
	s := f.Sections[0]
	if len(s.Relocs) != len(icons)+1 {
		t.Fatalf("%d relocations, want %d", len(s.Relocs), len(icons)+1)
	}
	for _, r := range s.Relocs {
		if r.Type != 3 || r.SymbolTableIndex != 0 {
			t.Fatalf("relocation %+v", r)
		}
	}
	if len(f.Symbols) != 1 || f.Symbols[0].Name != ".rsrc" || f.Symbols[0].SectionNumber != 1 {
		t.Fatalf("symbols %+v", f.Symbols)
	}
	raw, err := s.Data()
	if err != nil {
		t.Fatal(err)
	}
	u16 := func(o int) int { return int(binary.LittleEndian.Uint16(raw[o:])) }
	u32 := func(o int) uint32 { return binary.LittleEndian.Uint32(raw[o:]) }
	// entries of the directory at o: (id, offset) pairs.
	entries := func(o int) [][2]uint32 {
		var out [][2]uint32
		for i := 0; i < u16(o+12)+u16(o+14); i++ {
			out = append(out, [2]uint32{u32(o + 16 + 8*i), u32(o + 16 + 8*i + 4)})
		}
		return out
	}
	// leaf follows ID dir → language dir → data entry → bytes.
	leaf := func(idOff uint32) []byte {
		lang := entries(int(idOff &^ subdir))
		if len(lang) != 1 || lang[0][0] != langEnUS || lang[0][1]&subdir != 0 {
			t.Fatalf("language level %v", lang)
		}
		de := int(lang[0][1])
		at, size := u32(de), u32(de+4)
		return raw[at : at+size]
	}
	types := entries(0)
	if len(types) != 2 || types[0][0] != rtIcon || types[1][0] != rtGroupIcon {
		t.Fatalf("types %v", types)
	}
	ids := entries(int(types[0][1] &^ subdir))
	for i, e := range ids {
		if e[0] != uint32(i+1) || !bytes.Equal(leaf(e[1]), icons[i].png) {
			t.Fatalf("icon %d: id %d or its bytes differ", i, e[0])
		}
	}
	g := entries(int(types[1][1] &^ subdir))
	if len(g) != 1 || g[0][0] != 1 {
		t.Fatalf("group %v", g)
	}
	grp := leaf(g[0][1])
	if binary.LittleEndian.Uint16(grp[2:]) != 1 || int(binary.LittleEndian.Uint16(grp[4:])) != len(icons) {
		t.Fatalf("GRPICONDIR % x", grp[:6])
	}
	last := grp[6+14*2:]
	if last[0] != 0 || binary.LittleEndian.Uint16(last[12:]) != 3 || int(binary.LittleEndian.Uint32(last[8:])) != len(icons[2].png) {
		t.Fatalf("the 256 entry % x", last)
	}
	// The same input, the same bytes.
	if !bytes.Equal(obj, rsrcObject(icons)) {
		t.Fatal("not reproducible")
	}
}
