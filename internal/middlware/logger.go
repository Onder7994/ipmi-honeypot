package middlware

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"
	"time"
)

type LogEntry struct {
	Time   string `json:"time"`
	Dir    string `json:"dir"` // client->server |server->client
	Src    string `json:"src"`
	Dst    string `json:"dst"`
	Size   int    `json:"size"`
	Tag    string `json:"tag,omitempty"` // rmcp+, rakp, impi..
	Hex    string `json:"hex"`           // first N byte packeg in hex
	Sensor string `json:"sensor"`        // honeypot name
}

var (
	logFile *os.File
	bw      *bufio.Writer
	mu      sync.Mutex
)

func InitLogger(path string) error {
	mu.Lock()
	defer mu.Unlock()
	if path == "-" || path == "" {
		bw = bufio.NewWriter(os.Stdout)
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	logFile = f
	bw = bufio.NewWriter(f)
	return nil
}

func CloseLogger() {
	mu.Lock()
	defer mu.Unlock()
	if bw != nil {
		_ = bw.Flush()
	}
	if logFile != nil {
		_ = logFile.Close()
	}
}

func LogPacket(e LogEntry) {
	mu.Lock()
	defer mu.Unlock()
	if e.Time == "" {
		e.Time = time.Now().Format(time.RFC3339Nano)
	}
	b, _ := json.Marshal(e)
	if bw == nil {
		bw = bufio.NewWriter(os.Stdout)
	}
	_, _ = bw.Write(b)
	_ = bw.WriteByte('\n')
	_ = bw.Flush()
}
