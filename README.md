# comic-converter

A command-line tool to convert a folder of images into a .cbz (comic book zip) archive.

## Features
- **Natural Order Sorting**: Images are sorted naturally (e.g., `page2` comes before `page10`).
- **No Recompression**: Images are stored in the archive without recompression (using `zip.Store`), preserving original quality.
- **Padding**: Optional zero-padding for filenames inside the archive (e.g., `0001.jpg`).
- **Recursive**: Option to include images from subfolders.
- **Multiple Formats**: Supports `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`, `.bmp`, `.avif`, `.tif`, and `.tiff`.

## Usage
```bash
img2cbz [flags] <folder>
```

### Flags
- `-o <path>`: Specify the output `.cbz` path. If omitted, it defaults to `<folder_name>.cbz` next to the folder.
- `-pad`: Rename pages inside the archive to zero-padded numbers (e.g., `0001.jpg`, `0002.jpg`).
- `-r`: Include images from subfolders.

## Example
```bash
img2cbz -o my_comic.cbz -pad -r ./my_comic_folder
```
```
