# web-data-editor

A browser-based data editing tool for CSV, TSV, JSON, and Markdown tables.
It runs entirely in the browser using Go WebAssembly (WASM) with plain HTML, CSS, and JavaScript (no external frameworks or server-side processing required).

## feature

* Create new empty tables (1–50 rows × 1–50 columns)
* Load and parse CSV / TSV / JSON / Markdown files (`LF` / `CR+LF` / `CR` line endings; disabled for `JSON` and `Markdown`)
* Edit table data directly in the browser
  * Edit cell values
  * Insert / delete rows and columns (`＋` / `-`)
  * Assign sequential numbers to a row or column (`N`)
  * Duplicate a row or column (`C`)
* Copy and paste table data in memory (independent from the OS clipboard; cleared on page reload)
* Convert and save edited data as CSV / TSV / JSON / Markdown (`LF` / `CR+LF` / `CR` line endings; disabled for `JSON` and `Markdown`, `Markdown` uses `LF`)
* Copy generated Markdown table text directly to the clipboard
* View the built-in manual

## How to use

### Create new data

1. Click the `新規作成` button in the header
2. In the form, select the number of rows and columns (1–50)
3. Click the `新規作成` button inside the form
4. A new empty table is displayed on the screen

### Editing from the file

1. Click the `ファイル読み込み` button in the header
2. Select the file format (`CSV` / `TSV` / `JSON` / `Markdown`)
3. Select the line ending (`LF` / `CR+LF` / `CR`; disabled for `JSON` and `Markdown`)
4. Select a file from the file input
5. Click the `読み込み` button
6. The data is loaded into the editable table on the screen

### Row and column operations

* Each column header provides buttons to:
  * `＋` : Insert a new empty column (left of column 1, or right of the target column)
  * `-` : Delete the target column (at least 1 column is always kept)
  * `N` : Fill sequential numbers (`1, 2, 3, ...`) from top to bottom
  * `C` : Duplicate the target column immediately to its right
* The right end of each row (`行操作`) provides the same buttons for rows:
  * `＋` : Insert a new empty row (above row 1, or below the target row)
  * `-` : Delete the target row (at least 1 row is always kept)
  * `N` : Fill sequential numbers (`1, 2, 3, ...`) from left to right
  * `C` : Duplicate the target row immediately below

### Clear edited data

1. Click the `クリア` button in the header
2. Confirm in the dialog to clear all table data

### Copy and paste table data (in-memory)

1. Click the `コピー` button in the header (enabled when table data exists) to store a deep copy of the current table in memory
2. Optionally create a new table, load another file, edit cells, or clear the table
3. Click the `ペースト` button in the header (enabled when copied data is stored in memory)
4. If the current table has data, confirm replacement in the dialog
5. The current table is replaced with the stored data (the stored data remains in memory for repeated pasting until overwritten or the page is reloaded)

Note: The header `コピー` / `ペースト` buttons operate on in-memory table data and are separate from the `クリップボードにコピー` button in the Markdown save form.

### Save and download to edited data

1. Click the `保存` button in the header (enabled when table data exists)
2. Select the file format (`CSV` / `TSV` / `JSON` / `Markdown`)
3. Select the line ending (`LF` / `CR+LF` / `CR`; disabled for `JSON` and `Markdown`; `Markdown` outputs `LF`)
4. Click `保存 (ダウンロード)` to download the file

Note: When `Markdown` is selected, row 1 is exported as the header row, and you can also click `クリップボードにコピー` to copy the formatted Markdown table.

### View manual

1. Click the `マニュアル` button in the header to toggle the built-in manual view
