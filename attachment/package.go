package attachment

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unicode/utf16"

	"github.com/go-filesystems/cfb"
)

// CLSID of the Windows OLE Package handler. CFB stores the first three GUID
// fields in little-endian order.
var packageClass = [16]byte{0x0c, 0x00, 0x03, 0x00, 0, 0, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46}

func textPackage(filename string, text []byte) ([]byte, error) {
	writer := cfb.NewWriter()
	writer.SetRoot(cfb.Attrs{CLSID: packageClass})
	// Package's CompObj identifies its display label and registered class.
	// ObjInfo stores the icon display settings matching desktop Word.
	compObj := []byte{1, 0, 0xfe, 0xff, 3, 10, 0, 0, 0xff, 0xff, 0xff, 0xff}
	compObj = append(compObj, packageClass[:]...)
	compObj = append(compObj, 12, 0, 0, 0)
	compObj = append(compObj, "OLE Package\x00"...)
	compObj = append(compObj, 0, 0, 0, 0, 8, 0, 0, 0)
	compObj = append(compObj, "Package\x00"...)
	compObj = append(compObj, 0xf4, 0x39, 0xb2, 0x71)
	compObj = append(compObj, make([]byte, 12)...)
	for _, stream := range []struct {
		name string
		data []byte
	}{
		{"\x01CompObj", compObj},
		{"\x03ObjInfo", []byte{0x40, 0, 3, 0, 1, 0}},
		{"\x01Ole10Native", nativeText(filename, text)},
	} {
		if err := writer.AddStream(stream.name, stream.data, cfb.Attrs{}); err != nil {
			return nil, fmt.Errorf("create text attachment stream: %w", err)
		}
	}
	var output bytes.Buffer
	if _, err := writer.WriteTo(&output); err != nil {
		return nil, fmt.Errorf("write text attachment package: %w", err)
	}
	return output.Bytes(), nil
}

func nativeText(filename string, text []byte) []byte {
	// MS-OLEDS defines the native stream framing. The Windows Packager
	// convention inside it includes basename, source name, extraction name,
	// payload and three Unicode names. Keeping the same basename in each
	// slot preserves activation without embedding caller or host paths.
	var order = binary.LittleEndian
	data := make([]byte, 4, 64+9*len(filename)+len(text))
	data = order.AppendUint16(data, 2)
	data = append(data, filename...)
	data = append(data, 0)
	data = append(data, filename...)
	data = append(data, 0)
	data = order.AppendUint32(data, 3<<16)
	data = order.AppendUint32(data, uint32(len(filename)+1))
	data = append(data, filename...)
	data = append(data, 0)
	data = order.AppendUint32(data, uint32(len(text)))
	data = append(data, text...)
	unicodeName := utf16.Encode([]rune(filename))
	for range 3 {
		data = order.AppendUint32(data, uint32(len(unicodeName)))
		for _, unit := range unicodeName {
			data = order.AppendUint16(data, unit)
		}
	}
	order.PutUint32(data, uint32(len(data)-4))
	return data
}
