package downloader

import (
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "regexp"
    "strings"
    "time"
)

type Downloader struct {
    maxFileSize int64
    client      *http.Client
}

type OutplayedLink struct {
    URL      string
    Category string 
    ClipID   string
}

func New(maxFileSize int64) *Downloader {
    return &Downloader{
        maxFileSize: maxFileSize,
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

var outplayedLinkRegex = regexp.MustCompile(`https://outplayed\.tv/(media|[a-zA-Z0-9]+)/([a-zA-Z0-9]+)/?`)

func (d *Downloader) ExtractOutplayedLinks(content string) []OutplayedLink {
    matches := outplayedLinkRegex.FindAllStringSubmatch(content, -1)
    var links []OutplayedLink
    
    for _, match := range matches {
        if len(match) >= 3 {
            links = append(links, OutplayedLink{
                URL:      match[0],
                Category: match[1],
                ClipID:   match[2],
            })
        }
    }
    
    return links
}

func (d *Downloader) GetVideoURL(outplayedURL string) (string, error) {
    // This is a simplified approach - you might need to inspect the actual
    // Outplayed page structure to get the direct video link
    resp, err := d.client.Get(outplayedURL)
    if err != nil {
        return "", fmt.Errorf("failed to fetch outplayed page: %w", err)
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", fmt.Errorf("failed to read response body: %w", err)
    }

		pattern := `src="([^"]*\.mp4[^"]*)"`

    bodyStr := string(body)
		videoRegex := regexp.MustCompile(pattern)
		matches := videoRegex.FindStringSubmatch(bodyStr)
		
		if len(matches) >= 2 {
				videoURL := strings.ReplaceAll(matches[1], `\/`, `/`)
				if strings.Contains(videoURL, ".mp4") || strings.Contains(videoURL, "video") {
						fmt.Println("Found video URL: ", videoURL)
						return videoURL, nil
				}
		}

    return "", fmt.Errorf("could not find video URL in page")}

func (d *Downloader) DownloadVideo(videoURL, outputPath string) (int64, error) {
    resp, err := d.client.Get(videoURL)
    if err != nil {
        return 0, fmt.Errorf("failed to download video: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return 0, fmt.Errorf("failed to download video: status code %d", resp.StatusCode)
    }

    // Check content length if available
    if resp.ContentLength > 0 && resp.ContentLength > d.maxFileSize {
        return 0, fmt.Errorf("file too large: %d bytes (max: %d)", resp.ContentLength, d.maxFileSize)
    }

    // Create output directory if it doesn't exist
    if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
        return 0, fmt.Errorf("failed to create output directory: %w", err)
    }

    // Create output file
    out, err := os.Create(outputPath)
    if err != nil {
        return 0, fmt.Errorf("failed to create output file: %w", err)
    }
    defer out.Close()

    // Copy with size limit
    written, err := io.CopyN(out, resp.Body, d.maxFileSize)
    if err != nil && err != io.EOF {
        return written, fmt.Errorf("failed to copy video data: %w", err)
    }

    return written, nil
}

