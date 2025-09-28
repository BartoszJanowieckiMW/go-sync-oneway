# go-sync-oneway

A simple **one-way file synchronization CLI** written in Go.  
It copies files from a source directory to a target directory based on file metadata or checksums.  
Synchronization runs **once per execution** (no continuous monitoring).

---

## Features

- 🔄 **One-way sync**: `source → target`  
- 📂 **Copy new files** if they exist only in source  
- ✏️ **Overwrite files** if they differ in size, modification time, or checksum  
- 🗑️ **Optional delete**: remove files from target that no longer exist in source (`--delete-missing`)  
- ⚡ **Parallel workers**: speeds up copy operations  
- 🛠️ **Configurable strategy**:  
  - `size-mtime` (default): compare file size + modification time  
  - `checksum`: compare file contents using SHA-256  
- 📝 **Logging**: clear logs for copy, overwrite, delete, and errors  
- 🚫 **Error handling**: logs issues (e.g., "file in use") but continues syncing  
- ✅ **Cross-platform**: tested on Windows, Linux, macOS  

---

## Installation

### Build from source
```bash
git clone https://github.com/yourname/go-sync-oneway.git
cd go-sync-oneway
go build -o bin/go-sync-oneway ./cmd/sync
````

### Check version

```bash
go version
```

Make sure you have **Go 1.18+**.

---

## Usage

Basic run:

```bash
go-sync-oneway -source /path/to/source -target /path/to/target
```

### Options

| Flag              | Description                                                  | Default      |
| ----------------- | ------------------------------------------------------------ | ------------ |
| `-source`         | Path to the source directory (required)                      | –            |
| `-target`         | Path to the target directory (required)                      | –            |
| `-delete-missing` | Delete files from target if they do not exist in source      | `false`      |
| `-workers`        | Number of parallel IO workers                                | `NumCPU()`   |
| `-strategy`       | File comparison strategy: `size-mtime` or `checksum`         | `size-mtime` |
| `-quiet`          | Suppress detailed logs (only errors and summary are printed) | `false`      |

---

## Advanced Flags

### `-workers`

* **Description:** Number of parallel worker goroutines for copying/deleting files.
* **Default:** Number of CPU cores (`NumCPU()`).
* **How it works:**

  * `--workers 1` → sequential processing (slower, but minimal disk thrashing).
  * `--workers 8` → up to 8 files copied in parallel.
* **When to adjust:**

  * On **HDDs**: use fewer workers (e.g., 2–4) to avoid head thrashing.
  * On **SSDs/NVMe**: more workers (8–16) can maximize throughput.

---

### `-strategy`

* **Description:** How files are compared between `source` and `target`.
* **Options:**

  * `size-mtime` (default): files differ if **size** or **last modified time** differ.

    * Fast and efficient for typical backups.
  * `checksum`: compares file **content** via SHA-256 hash.

    * Guarantees detection of any change, even if size and modtime are identical.
    * Slower on large files because every byte must be read.
* **When to use:**

  * `size-mtime` → for most backups.
  * `checksum` → when exact integrity is required.

---

### `-quiet`

* **Description:** Suppresses detailed logging.
* **How it works:**

  * Without flag → logs every operation: `COPY`, `OVERWRITE`, `DELETE`, errors.
  * With flag → logs only **errors** and final **SUMMARY**.
* **When to use:**

  * For large sync jobs to reduce log noise.
  * In automated scripts where only success/failure matters.

---

## Examples

### Copy new & overwrite modified files

```bash
go-sync-oneway --source ./dock/test1 --target ./dock/test2
```

### Include deletion of orphaned files

```bash
go-sync-oneway --source ./dock/test1 --target ./dock/test2 --delete-missing
```

### Use checksum strategy

```bash
go-sync-oneway --source ./dock/test1 --target ./dock/test2 --strategy checksum
```

### Quiet mode (only errors + summary)

```bash
go-sync-oneway --source ./dock/test1 --target ./dock/test2 --quiet
```

---

## Example Output

```text
2025/09/28 15:03:21 COPY b.txt
2025/09/28 15:03:21 OVERWRITE c.txt
2025/09/28 15:03:21 ERROR copy locked.txt → target/locked.txt: failed to open source file "locked.txt": The process cannot access the file because it is being used by another process.
2025/09/28 15:03:21 SUMMARY: copied=1 overwritten=1 deleted=0 errors=1
```

---

## Development

Run all tests:

```bash
go test -v ./...
```

---

## Error Diagnostics

* **"The process cannot access the file because it is being used by another process"**
  → Close the file in editors or applications, then re-run sync.

* **Permission denied**
  → Check file/folder permissions. Run with elevated privileges if necessary.

* **Checksum strategy is slow**
  → Use the default `size-mtime` unless exact content comparison is required.

---

## License

MIT — feel free to use and modify.