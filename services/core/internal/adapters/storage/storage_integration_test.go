//go:build integration

package storage

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const partSize = 5 << 20

func open(t *testing.T) (*Store, map[string]string) {
	t.Helper()
	settings, err := platform.RequireSettings(append([]string{"S3_BUCKET_ATTACHMENTS"}, SettingNames...)...)
	if err != nil {
		t.Fatal(err)
	}
	store, err := FromSettings(settings)
	if err != nil {
		t.Fatal(err)
	}
	return store, settings
}

func newPlace() ports.FilePlace {
	return ports.FilePlace{Area: ports.SOPUploads, TenantID: uuid.New().String(), FileID: uuid.New().String()}
}

// Sends a request as a browser would, with nothing but the link.
func send(t *testing.T, method, link string, content []byte) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, link, bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatal(err)
	}
	return response.StatusCode
}

func read(t *testing.T, store *Store, place ports.FilePlace) []byte {
	t.Helper()
	file, err := store.Open(t.Context(), place)
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(file)
	if err := errors.Join(err, file.Close()); err != nil {
		t.Fatal(err)
	}
	return content
}

func TestAnInterruptedUploadContinues(t *testing.T) {
	store, _ := open(t)
	place, other := newPlace(), newPlace()
	content := bytes.Repeat([]byte("SYNTHETIC "), partSize/10+100)
	first, second := content[:partSize], content[partSize:]

	upload, err := store.StartUpload(t.Context(), place, "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	if parts, err := store.UploadedParts(t.Context(), place, upload); err != nil || len(parts) != 0 {
		t.Fatalf("a new upload has parts: %v, %v", parts, err)
	}
	link := func(number int, size int, lifetime time.Duration) string {
		t.Helper()
		text, err := store.PartLink(t.Context(), place, upload, number, int64(size), lifetime)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}

	// The second part arrives first, and the connection drops before the other.
	secondLink := link(2, len(second), time.Minute)
	if status := send(t, http.MethodPut, secondLink, second); status != http.StatusOK {
		t.Fatalf("sending a part gave %d", status)
	}
	parts, err := store.UploadedParts(t.Context(), place, upload)
	if err != nil || len(parts) != 1 || parts[0].Number != 2 || parts[0].Size != int64(len(second)) {
		t.Fatalf("after one part: %+v, %v", parts, err)
	}

	firstLink := link(1, len(first), time.Minute)
	expired := link(1, len(first), time.Second)
	time.Sleep(2 * time.Second)
	unsigned, _, _ := strings.Cut(firstLink, "?")
	for name, refused := range map[string]struct {
		method, link string
		content      []byte
	}{
		"another size":           {http.MethodPut, firstLink, first[1:]},
		"another part":           {http.MethodPut, strings.Replace(firstLink, "partNumber=1", "partNumber=3", 1), first},
		"another tenant's place": {http.MethodPut, strings.Replace(firstLink, place.TenantID, other.TenantID, 1), first},
		"an expired link":        {http.MethodPut, expired, first},
		"no signature":           {http.MethodPut, unsigned, first},
		"reading with the link":  {http.MethodGet, firstLink, nil},
	} {
		if status := send(t, refused.method, refused.link, refused.content); status != http.StatusForbidden {
			t.Errorf("%s gave %d", name, status)
		}
	}

	if status := send(t, http.MethodPut, firstLink, first); status != http.StatusOK {
		t.Fatalf("sending the missing part gave %d", status)
	}
	parts, err = store.UploadedParts(t.Context(), place, upload)
	if err != nil || len(parts) != 2 || parts[0].Number != 1 {
		t.Fatalf("after two parts: %+v, %v", parts, err)
	}
	if err := store.FinishUpload(t.Context(), place, upload, parts); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(t, store, place), content) {
		t.Error("the file differs from what was sent")
	}

	// A link that is still valid must not change a file that has been checked.
	if status := send(t, http.MethodPut, firstLink, bytes.Repeat([]byte("x"), partSize)); status == http.StatusOK {
		t.Error("a link still works after the upload finished")
	}
	if !bytes.Equal(read(t, store, place), content) {
		t.Error("the file changed after it was finished")
	}
	if status := send(t, http.MethodGet, unsigned, nil); status != http.StatusForbidden {
		t.Errorf("anyone can read the file: %d", status)
	}
	if _, err := store.Open(t.Context(), other); !errors.Is(err, ports.ErrNoFile) {
		t.Errorf("a missing file: %v", err)
	}
}

func TestFilesAndUploadsAreDeleted(t *testing.T) {
	store, _ := open(t)
	place := newPlace()
	if err := store.Save(t.Context(), place, "text/plain", []byte("SYNTHETIC SOP")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, store, place); string(got) != "SYNTHETIC SOP" {
		t.Errorf("read %q", got)
	}
	upload, err := store.StartUpload(t.Context(), newPlace(), "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := store.Delete(t.Context(), place); err != nil {
			t.Errorf("delete: %v", err)
		}
		if err := store.CancelUpload(t.Context(), place, upload); err != nil {
			t.Errorf("cancel: %v", err)
		}
	}
	if _, err := store.Open(t.Context(), place); !errors.Is(err, ports.ErrNoFile) {
		t.Errorf("a deleted file: %v", err)
	}
}

func TestTheCoreHasOnlyItsOwnBuckets(t *testing.T) {
	store, settings := open(t)
	denied := func(what string, err error) {
		t.Helper()
		if answer, ok := errors.AsType[smithy.APIError](err); !ok || answer.ErrorCode() != "AccessDenied" {
			t.Errorf("%s: %v", what, err)
		}
	}
	// The test stack creates this bucket, which belongs to no service.
	const foreign = "not-for-the-core"
	_, err := store.client.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{Bucket: aws.String(foreign)})
	denied("list another bucket", err)
	_, err = store.client.PutObject(t.Context(), &s3.PutObjectInput{
		Bucket: aws.String(foreign), Key: aws.String("x"), Body: strings.NewReader("x"),
	})
	denied("write to another bucket", err)
	_, err = store.client.CreateBucket(t.Context(), &s3.CreateBucketInput{Bucket: aws.String("new-bucket")})
	denied("create a bucket", err)
	_, err = store.client.DeleteBucket(t.Context(), &s3.DeleteBucketInput{Bucket: aws.String(settings["S3_BUCKET_SOP_UPLOADS"])})
	denied("delete a bucket", err)
	_, err = store.client.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{Bucket: aws.String(settings["S3_BUCKET_ATTACHMENTS"])})
	if err != nil {
		t.Errorf("list attachments: %v", err)
	}
}
