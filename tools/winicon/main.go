// winicon writes the Windows app's icon as a COFF object the Go linker takes
// into vkturn.exe (any *.syso in a package's directory is linked in): an
// .rsrc section with RT_ICON entries and the RT_GROUP_ICON that Explorer,
// "Apps" and the taskbar show. Built from this tree — the mark is
// cmd/vkturn/art, the object is written here — so no resource compiler and
// no binary from elsewhere is needed (windows/build.sh runs it).
//
//	go run ./tools/winicon -o cmd/vkturn/rsrc_windows_amd64.syso
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/cacggghp/vk-turn-proxy/cmd/vkturn/art"
)

// The sizes Windows asks for: the small icon, the list views, Explorer's
// large and extra-large icons. PNG entries are read by Windows Vista and up.
var sizes = []int{16, 20, 24, 32, 40, 48, 64, 256}

func main() {
	out := flag.String("o", "", "the .syso to write")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "winicon -o <file>.syso")
		os.Exit(2)
	}
	var icons []icon
	for _, n := range sizes {
		icons = append(icons, icon{size: n, png: art.PNG(n, art.Connected)})
	}
	if err := os.WriteFile(*out, rsrcObject(icons), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
