package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"
)

const (
	maxPart = 4 << 20 // unpacked size of one part of an uploaded workbook
	maxRows = 2000
	maxCols = 60
)

var errNotBook = errors.New("that is not an Excel (.xlsx) file CarTrak can read")

type richText struct {
	T string   `xml:"t"`
	R []string `xml:"r>t"`
}

func (t richText) text() string { return t.T + strings.Join(t.R, "") }

// Read is the text of every cell of the first sheet, by row and column. Numbers, dates and times come as the plain numbers the file holds.
func Read(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errNotBook
	}
	part := func(name string, into any) (bool, error) {
		f, err := zr.Open(name)
		if err != nil {
			return false, nil
		}
		defer f.Close()
		b, err := io.ReadAll(io.LimitReader(f, maxPart+1))
		if err != nil || len(b) > maxPart || xml.Unmarshal(b, into) != nil {
			return true, errNotBook
		}
		return true, nil
	}
	var shared struct {
		SI []richText `xml:"si"`
	}
	if _, err := part("xl/sharedStrings.xml", &shared); err != nil {
		return nil, err
	}
	var sheet struct {
		Rows []struct {
			Cells []struct {
				R  string   `xml:"r,attr"`
				T  string   `xml:"t,attr"`
				V  string   `xml:"v"`
				IS richText `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if found, err := part("xl/worksheets/sheet1.xml", &sheet); err != nil || !found || len(sheet.Rows) > maxRows {
		return nil, errNotBook
	}
	out := make([][]string, len(sheet.Rows))
	for i, row := range sheet.Rows {
		for _, c := range row.Cells {
			at := 0
			for _, ch := range c.R {
				if ch < 'A' || ch > 'Z' || at > maxCols {
					break
				}
				at = at*26 + int(ch-'A') + 1
			}
			if at < 1 || at > maxCols {
				continue
			}
			v := c.V
			switch c.T {
			case "s":
				n, err := strconv.Atoi(v)
				if err != nil || n < 0 || n >= len(shared.SI) {
					return nil, errNotBook
				}
				v = shared.SI[n].text()
			case "inlineStr":
				v = c.IS.text()
			}
			for len(out[i]) < at {
				out[i] = append(out[i], "")
			}
			out[i][at-1] = strings.TrimSpace(v)
		}
	}
	return out, nil
}
