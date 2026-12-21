// Command icns builds the three embedded PNGs from the original artwork.
// It has no dependency on the desktop entry point or native UI libraries.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"log"
	"os"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

func main() {
	f, err := os.Open("assets/music-box.webp")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	art, err := webp.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	var entries bytes.Buffer
	for index, kind := range []string{"ic07", "ic08", "ic09"} {
		size := 128 << index
		dst := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(dst, dst.Bounds(), art, art.Bounds(), draw.Src, nil)
		var part bytes.Buffer
		if err := png.Encode(&part, dst); err != nil {
			log.Fatal(err)
		}
		entries.WriteString(kind)
		entries.Write(binary.BigEndian.AppendUint32(nil, uint32(8+part.Len())))
		entries.Write(part.Bytes())
	}
	data := binary.BigEndian.AppendUint32([]byte("icns"), uint32(8+entries.Len()))
	if _, err := os.Stdout.Write(append(data, entries.Bytes()...)); err != nil {
		log.Fatal(err)
	}
}
