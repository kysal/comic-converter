// img2cbz converts a folder of images into a .cbz (comic book zip) archive.
//
// Usage:
//
//	img2cbz [-o output.cbz] [-pad] [-r] <folder>
//
// Images are sorted in natural order (page2 before page10) and stored in the
// archive without recompression, since image formats are already compressed.
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

var imageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".avif": true, ".tif": true, ".tiff": true,
}

func main() {
	out := flag.String("o", "", "output .cbz path (default: <folder name>.cbz next to the folder)")
	pad := flag.Bool("pad", false, "rename pages inside the archive to zero-padded numbers (0001.jpg, 0002.jpg, ...)")
	recursive := flag.Bool("r", false, "include images from subfolders")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <folder>\n\nFlags:\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	dir := filepath.Clean(flag.Arg(0))
	if err := run(dir, *out, *pad, *recursive); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(dir, out string, pad, recursive bool) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", dir)
	}

	if out == "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		out = abs + ".cbz"
	}
	if !strings.EqualFold(filepath.Ext(out), ".cbz") {
		out += ".cbz"
	}

	files, err := collectImages(dir, recursive)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no images found in %s", dir)
	}

	// Don't accidentally pack the output file into itself.
	if absOut, err := filepath.Abs(out); err == nil {
		filtered := files[:0]
		for _, f := range files {
			if absF, err := filepath.Abs(f); err == nil && absF == absOut {
				continue
			}
			filtered = append(filtered, f)
		}
		files = filtered
	}

	if err := writeCBZ(out, dir, files, pad); err != nil {
		os.Remove(out) // don't leave a half-written archive behind
		return err
	}

	fmt.Printf("Wrote %s (%d pages)\n", out, len(files))
	return nil
}

func collectImages(dir string, recursive bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != dir && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") { // skip hidden files like .DS_Store
			return nil
		}
		if imageExts[strings.ToLower(filepath.Ext(d.Name()))] {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return naturalLess(files[i], files[j]) })
	return files, nil
}

func writeCBZ(out, root string, files []string, pad bool) (err error) {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()

	zw := zip.NewWriter(f)
	defer func() {
		if cerr := zw.Close(); err == nil {
			err = cerr
		}
	}()

	width := len(fmt.Sprint(len(files)))
	if width < 4 {
		width = 4
	}

	for i, path := range files {
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if pad {
			name = fmt.Sprintf("%0*d%s", width, i+1, strings.ToLower(filepath.Ext(path)))
		}
		if err := addFile(zw, path, name); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Printf("  [%d/%d] %s\n", i+1, len(files), name)
	}
	return nil
}

func addFile(zw *zip.Writer, path, name string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = name
	hdr.Method = zip.Store // images are already compressed

	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, src)
	return err
}

// naturalLess compares strings so that embedded numbers sort numerically
// (page2 < page10), case-insensitively.
func naturalLess(a, b string) bool {
	ra, rb := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	i, j := 0, 0
	for i < len(ra) && j < len(rb) {
		if unicode.IsDigit(ra[i]) && unicode.IsDigit(rb[j]) {
			si := i
			for i < len(ra) && unicode.IsDigit(ra[i]) {
				i++
			}
			sj := j
			for j < len(rb) && unicode.IsDigit(rb[j]) {
				j++
			}
			na := strings.TrimLeft(string(ra[si:i]), "0")
			nb := strings.TrimLeft(string(rb[sj:j]), "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			continue
		}
		if ra[i] != rb[j] {
			return ra[i] < rb[j]
		}
		i++
		j++
	}
	return len(ra)-i < len(rb)-j
}
