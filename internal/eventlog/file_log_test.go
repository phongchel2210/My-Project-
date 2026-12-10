package eventlog

import (
	"lesson5/internal/models"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newEvent(eventType, uuid string) models.UserEvent {
	return models.UserEvent{
		Type:     eventType,
		UserUUID: uuid,
		Email:    uuid + "@example.com",
		Time:     time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
	}
}

func TestAppendAndReadLast(t *testing.T) {
	// t.TempDir() tạo thư mục tạm, tự xóa khi test xong
	log, err := NewFileLog(filepath.Join(t.TempDir(), "logs", "events.log"))
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"u1", "u2", "u3"} {
		if err := log.Append(newEvent(models.EventUserCreated, id)); err != nil {
			t.Fatal(err)
		}
	}

	events, err := log.ReadLast(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("muốn 2 sự kiện, nhận được %d", len(events))
	}
	if events[0].UserUUID != "u2" || events[1].UserUUID != "u3" {
		t.Errorf("phải trả về 2 sự kiện cuối theo đúng thứ tự, nhận được %+v", events)
	}
	if want := newEvent(models.EventUserCreated, "u3"); events[1] != want {
		t.Errorf("đọc lại không giống lúc ghi:\nmuốn  %+v\nnhận  %+v", want, events[1])
	}
}

func TestReadLast_FileNotExist(t *testing.T) {
	log, _ := NewFileLog(filepath.Join(t.TempDir(), "events.log"))

	events, err := log.ReadLast(10)
	if err != nil || len(events) != 0 {
		t.Fatalf("chưa có file thì phải trả danh sách rỗng, nhận được %v, %v", events, err)
	}
}

func TestReadLast_SkipsInvalidLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.log")
	if err := os.WriteFile(path, []byte("dòng rác không đúng định dạng\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	log, _ := NewFileLog(path)
	log.Append(newEvent(models.EventUserDeleted, "u1"))

	events, err := log.ReadLast(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Type != models.EventUserDeleted {
		t.Fatalf("phải bỏ qua dòng sai và chỉ đọc 1 sự kiện, nhận được %+v", events)
	}
}
