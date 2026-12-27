package fb2_scanner

import (
	"archive/zip"
	"fmt"
	"path"
	"strings"
	"sync"
	"time"

	"dev.maizy.ru/ponylib/fb2_parser/metadata"
	"dev.maizy.ru/ponylib/fb2_scanner/resource"
)

type ZipArchiveTarget struct {
	Path string
	UUID *string
}

func (z *ZipArchiveTarget) RId() resource.RId {
	return resource.RId{Scheme: "zip", Path: z.Path, Query: []resource.Q{{Key: "ext", Value: "fb2"}}}
}

func (z *ZipArchiveTarget) Type() TargetType {
	return ZipArchiveTargetType
}

func (z *ZipArchiveTarget) GetUUID() *string {
	return z.UUID
}

func (z *ZipArchiveTarget) Scan(ctx ScannerContext) <-chan ScannerResult {
	resultChan := make(chan ScannerResult, 8)
	wg := sync.WaitGroup{}

	go func() {
		defer close(resultChan)
		ctx.AcquireFileSemaphore()
		defer ctx.ReleaseFileSemaphore()
		zipFile, err := zip.OpenReader(z.Path)
		if err != nil {
			resultChan <- ScannerResult{
				Source:     &FileSource{z.Path},
				Error:      new(fmt.Errorf("unable to open zip archive %s: %w", z.Path, err)),
				FromTarget: z,
			}
			return
		}
		defer func() {
			_ = zipFile.Close()
		}()

		for _, file := range zipFile.File {
			filePath := file.Name
			baseName := path.Base(filePath)
			if strings.HasSuffix(baseName, ".fb2") && !strings.HasPrefix(baseName, ".") {
				wg.Add(1)
				source := ZipArchiveFileSource{Path: z.Path, FilePath: filePath}

				timers := ParseTimers{}
				extractStart := time.Now()
				fp, err := file.Open()
				timers.ExtractTimeNs = time.Since(extractStart).Nanoseconds()

				if err != nil {
					resultChan <- ScannerResult{
						Source:   &source,
						Metadata: nil,
						Error: new(
							fmt.Errorf("unable to open file %s in zip archive %s: %w", filePath, z.Path, err)),
						Timers:     timers,
						FromTarget: z,
					}
					wg.Done()
					continue
				}

				parseStart := time.Now()
				parseMetadata, err := metadata.ParseMetadata(fp)
				timers.ParseTimeNs = time.Since(parseStart).Nanoseconds()

				if err != nil {
					resultChan <- ScannerResult{
						Source:   &source,
						Metadata: nil,
						Error: new(
							fmt.Errorf("unable to parse metadata for %s in zip archive %s: %w", filePath, z.Path, err)),
						Timers:     timers,
						FromTarget: z,
					}
				} else {
					resultChan <- ScannerResult{
						Source:     &source,
						Metadata:   parseMetadata,
						Error:      nil,
						Timers:     timers,
						FromTarget: z,
					}
				}
				_ = fp.Close()
				wg.Done()
			}
		}
		wg.Wait()
	}()
	return resultChan
}
