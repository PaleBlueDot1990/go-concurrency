# Concurrent Image Processing Pipeline

## Concept Focus
This exercise applies all pipeline concepts from the previous exercises—generator, fan-out, done-channel cancellation—to a real-world problem: **concurrent thumbnail generation** from a directory of JPEG images. It demonstrates how to build a production-style, multi-stage, concurrent pipeline in Go.

### Key Takeaways
1. **Multi-Stage Real-World Pipeline**: The pipeline has three distinct stages: (1) walk the filesystem for image paths, (2) process images into thumbnails concurrently, and (3) save thumbnails to disk.
2. **Bounded Parallelism**: Instead of spawning a goroutine per image (which could overwhelm memory or I/O), a fixed pool of 5 worker goroutines (`numThumbnailer = 5`) processes images in parallel—a controlled fan-out.
3. **Error Propagation via Channels**: Both the file walker and the image processor communicate errors through channels and result structs, allowing the coordinator to detect and handle failures gracefully.
4. **Done Channel for Cancellation**: The `done` channel flows through every stage. If `setupPipeLine` encounters an error and returns early, `defer close(done)` fires, cancelling all in-flight goroutines—no leaks.

---

## Detailed Code Walkthrough

### The `result` Struct (Lines 16–20)
```go
type result struct {
    srcImagePath   string
    thumbnailImage *image.NRGBA
    err            error
}
```
A container for each processed image. It bundles the source path (for building the output filename), the generated thumbnail (as an `*image.NRGBA`), and any error encountered during processing. This is sent through the results channel from workers back to the coordinator.

---

### `main()` (Lines 22–34)
```go
func main() {
    if len(os.Args) < 2 {
        log.Fatal("need to send directory path of images")
    }
    start := time.Now()
    err := setupPipeLine(os.Args[1])
    ...
}
```
The entry point validates that a directory path was provided as a CLI argument, starts a timer, and delegates all work to `setupPipeLine`. The elapsed time is printed at the end to benchmark pipeline performance.

---

### `setupPipeLine(root)` — The Coordinator (Lines 36–55)
```go
func setupPipeLine(root string) error {
    done := make(chan struct{})
    defer close(done)

    paths, errc := walkFiles(done, root)
    results := processImage(done, paths)

    for r := range results {
        if r.err != nil {
            return r.err
        }
        saveThumbnail(r.srcImagePath, r.thumbnailImage)
    }

    if err := <-errc; err != nil {
        return err
    }
    return nil
}
```
This is the pipeline orchestrator. It:
1. Creates a `done` channel with `defer close(done)` so that **any** early return (including errors) cancels all goroutines.
2. **Stage 1**: Calls `walkFiles` which returns a `paths` channel (stream of image file paths) and an `errc` channel (for the walker's final error).
3. **Stage 2**: Passes `paths` into `processImage`, which returns a `results` channel of thumbnailed images.
4. **Stage 3**: Iterates over `results`, saving each thumbnail to disk. If any result carries an error, the function returns early (triggering `defer close(done)`).
5. After draining all results, it checks `errc` for any error from the filesystem walk.

---

### `walkFiles(done, root)` — Stage 1: Filesystem Discovery (Lines 57–87)
```go
func walkFiles(done <-chan struct{}, root string) (<-chan string, <-chan error) {
    paths := make(chan string)
    errc := make(chan error, 1)

    go func() {
        defer close(paths)
        errc <- filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
            ...
            contentType, _ := getFileContentType(path)
            if contentType != "image/jpeg" {
                return nil
            }
            select {
            case paths <- path:
            case <-done:
                return fmt.Errorf("walk cancelled")
            }
            return nil
        })
    }()

    return paths, errc
}
```
This stage walks the directory tree and streams discovered JPEG paths into the `paths` channel:
- **`errc` is buffered (`make(chan error, 1)`)**: This is critical. The error channel must hold one value without blocking, because the goroutine writes to `errc` after `filepath.Walk` completes—but no one reads `errc` until all results are processed. Without the buffer, this would deadlock.
- **Content-type sniffing via `getFileContentType`**: Instead of relying on file extensions (which can be misleading), the code reads the first 512 bytes of each file and uses `http.DetectContentType` to check for JPEG magic bytes.
- **Non-regular files are skipped**: `info.Mode().IsRegular()` filters out directories, symlinks, etc.
- **Done channel integration**: Each send is wrapped in `select { case paths <- path: case <-done: }`. If the downstream cancels, the walk aborts with a `"walk cancelled"` error.
- **`defer close(paths)`**: Ensures the channel is closed when the walk finishes (or is cancelled), which unblocks the downstream `range` loop.

---

### `processImage(done, paths)` — Stage 2: Concurrent Thumbnail Workers (Lines 89–129)
```go
func processImage(done <-chan struct{}, paths <-chan string) <-chan result {
    results := make(chan result)
    var wg sync.WaitGroup

    thumbnailer := func() {
        for srcImagePath := range paths {
            srcImage, err := imaging.Open(srcImagePath)
            if err != nil {
                select {
                case results <- result{srcImagePath, nil, err}:
                case <-done:
                    return
                }
            }
            thumbnailImage := imaging.Thumbnail(srcImage, 100, 100, imaging.Lanczos)
            select {
            case results <- result{srcImagePath, thumbnailImage, err}:
            case <-done:
                return
            }
        }
    }

    const numThumbnailer = 5
    for range numThumbnailer {
        wg.Add(1)
        go func() {
            thumbnailer()
            wg.Done()
        }()
    }

    go func() {
        wg.Wait()
        close(results)
    }()

    return results
}
```
This is the heart of the pipeline—a **bounded fan-out** stage:
- **Worker pool**: Exactly 5 goroutines (`numThumbnailer = 5`) run the `thumbnailer` closure concurrently. All 5 read from the same `paths` channel—Go's channel semantics guarantee each path is processed by exactly one worker.
- **`thumbnailer` closure**: Each worker loops over `paths` using `range`. For each path, it:
  1. Opens the source image via `imaging.Open`.
  2. If opening fails, sends an error result (or bails on `<-done`).
  3. Generates a 100×100 pixel thumbnail using Lanczos resampling (`imaging.Thumbnail`).
  4. Sends the result (or bails on `<-done`).
- **WaitGroup + close pattern**: A `WaitGroup` tracks the 5 workers. A separate goroutine waits for all workers to finish, then closes the `results` channel—signaling the coordinator to stop iterating.
- **Lanczos resampling**: `imaging.Lanczos` is a high-quality downscaling algorithm that produces sharper thumbnails than simpler methods like nearest-neighbor or bilinear.

---

### `saveThumbnail(srcImagePath, thumbnailImage)` — Stage 3: Output (Lines 131–142)
```go
func saveThumbnail(srcImagePath string, thumbnailImage *image.NRGBA) error {
    filename := filepath.Base(srcImagePath)
    dstImagePath := "thumbnail/" + filename
    err := imaging.Save(thumbnailImage, dstImagePath)
    ...
}
```
Extracts the base filename from the source path and saves the thumbnail into a `thumbnail/` directory. The `imaging.Save` function infers the output format from the file extension.

---

### `getFileContentType(file)` — Utility: MIME Type Detection (Lines 144–159)
```go
func getFileContentType(file string) (string, error) {
    out, err := os.Open(file)
    ...
    buffer := make([]byte, 512)
    _, err = out.Read(buffer)
    ...
    contentType := http.DetectContentType(buffer)
    return contentType, nil
}
```
Opens a file, reads its first 512 bytes (the standard sniff size), and uses Go's `http.DetectContentType` to determine the MIME type based on magic bytes. This is more reliable than checking file extensions. The file is properly closed via `defer out.Close()`.

---

## Pipeline Data Flow

```
┌─────────────┐    paths    ┌──────────────────┐   results   ┌────────────────┐
│  walkFiles  │───────────→ │  processImage    │────────────→ │ setupPipeLine  │
│  (1 walker) │  <-chan str  │  (5 workers)     │  <-chan res  │   (consumer)   │
└─────────────┘             └──────────────────┘              └────────────────┘
       ↑                            ↑                                ↑
       └────────────────────────────┴────────────────────────────────┘
                              done channel (cancellation)
```

1. `walkFiles` discovers JPEG files and streams paths into the `paths` channel.
2. 5 `thumbnailer` workers concurrently read paths, generate thumbnails, and send results.
3. `setupPipeLine` drains results and saves each thumbnail to disk.
4. The `done` channel provides cancellation across all stages if an error occurs.
