package eventlog

import (
	"bufio"
	"errors"
	"fmt"
	"lesson5/internal/models"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Ký tự ngăn cách các cột trong một dòng của file
const separator = " | "

// FileLog lưu lịch sử sự kiện vào một file văn bản, mỗi sự kiện một dòng:
//
//	2026-12-10T08:00:00Z | user.created | 0b6f...-uuid | a@gmail.com
type FileLog struct {
	path string
	mu   sync.Mutex // chỉ cho một goroutine đọc/ghi file tại một thời điểm
}

// NewFileLog tạo FileLog và tạo sẵn thư mục chứa file nếu chưa có.
func NewFileLog(path string) (*FileLog, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return &FileLog{path: path}, nil
}

// Append ghi thêm một sự kiện vào cuối file.
func (l *FileLog) Append(event models.UserEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// O_APPEND: ghi nối vào cuối file. O_CREATE: tạo file nếu chưa có. O_WRONLY: chỉ ghi.
	file, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	line := strings.Join([]string{
		event.Time.UTC().Format(time.RFC3339),
		event.Type,
		event.UserUUID,
		event.Email,
	}, separator)

	_, err = fmt.Fprintln(file, line) // Fprintln tự thêm ký tự xuống dòng
	return err
}

// ReadLast đọc file từng dòng và trả về tối đa limit sự kiện mới nhất.
func (l *FileLog) ReadLast(limit int) ([]models.UserEvent, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	file, err := os.Open(l.path)
	if errors.Is(err, os.ErrNotExist) {
		return []models.UserEvent{}, nil // chưa có sự kiện nào nên chưa có file
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	events := make([]models.UserEvent, 0)
	scanner := bufio.NewScanner(file) // bufio.Scanner đọc file theo từng dòng
	for scanner.Scan() {
		event, err := parseLine(scanner.Text())
		if err != nil {
			continue // bỏ qua dòng sai định dạng
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Chỉ giữ lại limit dòng cuối cùng
	if len(events) > limit {
		events = events[len(events)-limit:]
	}
	return events, nil
}

// parseLine tách một dòng văn bản thành struct UserEvent.
func parseLine(line string) (models.UserEvent, error) {
	parts := strings.Split(line, separator)
	if len(parts) != 4 {
		return models.UserEvent{}, errors.New("dòng không đủ 4 cột")
	}

	eventTime, err := time.Parse(time.RFC3339, parts[0])
	if err != nil {
		return models.UserEvent{}, err
	}

	return models.UserEvent{
		Time:     eventTime,
		Type:     parts[1],
		UserUUID: parts[2],
		Email:    parts[3],
	}, nil
}
