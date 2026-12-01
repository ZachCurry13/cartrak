package server

import (
	"archive/zip"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// backupEntry is the name of the database inside a backup zip.
const backupEntry = "cartrak.db"

// zipBackup writes src (a database copy) into a zip at dst as one file. The data compresses about ten times, which turns a download
// of a gigabyte into one of about a hundred megabytes.
func zipBackup(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(out)
	zw.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, flate.DefaultCompression) })
	w, err := zw.Create(backupEntry)
	if err == nil {
		_, err = io.Copy(w, in)
	}
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(dst)
	}
	return err
}

func isZip(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 4)
	n, _ := io.ReadFull(f, head)
	return n == 4 && string(head) == "PK\x03\x04"
}

// unzipBackup takes the database out of a backup zip and puts it at dst. A zip of a whole installation (core.db and one file per car)
// is not one car's backup, and is refused with a plain explanation.
func unzipBackup(zipPath, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("that zip could not be read")
	}
	defer zr.Close()
	var dbs []*zip.File
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() && strings.HasSuffix(strings.ToLower(f.Name), ".db") {
			dbs = append(dbs, f)
		}
	}
	switch {
	case len(dbs) == 0:
		return fmt.Errorf("there is no database in that zip")
	case len(dbs) > 1 || filepath.Base(dbs[0].Name) == "core.db":
		return fmt.Errorf("that zip holds a whole installation (the people and every car). Restore it by stopping CarTrak and replacing core.db and each car's database file in the data folder with the ones in the zip")
	}
	rc, err := dbs[0].Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, io.LimitReader(rc, maxRestoreBytes)) // never more than a restore may be
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(dst)
		return fmt.Errorf("could not unpack the backup: %w", err)
	}
	return nil
}
