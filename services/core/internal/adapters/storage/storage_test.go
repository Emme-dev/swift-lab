package storage

import (
	"maps"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	tenant = "0198c000-0000-7000-8000-000000000001"
	file   = "0198c000-0000-7000-8000-0000000000f1"
)

func settings(changes map[string]string) map[string]string {
	all := map[string]string{
		"S3_ENDPOINT": "http://storage.internal:8333", "S3_PUBLIC_ENDPOINT": "http://localhost:8333",
		"S3_REGION": "us-east-1", "S3_ACCESS_KEY_ID": "synthetic-id", "S3_SECRET_ACCESS_KEY": "synthetic-secret",
		"S3_BUCKET_SOP_UPLOADS": "sop-uploads",
	}
	maps.Copy(all, changes)
	return all
}

func TestStorageAddressesAreChecked(t *testing.T) {
	for _, name := range []string{"S3_ENDPOINT", "S3_PUBLIC_ENDPOINT"} {
		for _, address := range []string{"", "localhost:8333", "ftp://storage", "http://", "http://me:secret@storage", "http://storage/path"} {
			_, err := FromSettings(settings(map[string]string{name: address}))
			if err == nil || !strings.Contains(err.Error(), name) || strings.Contains(err.Error(), "secret") {
				t.Errorf("%s=%q: %v", name, address, err)
			}
		}
	}
}

func TestAPlaceMustNameOneTenantAndOneFile(t *testing.T) {
	store, err := FromSettings(settings(nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, place := range []ports.FilePlace{
		{},
		{Area: "attachments", TenantID: tenant, FileID: file},
		{Area: ports.SOPUploads, FileID: file},
		{Area: ports.SOPUploads, TenantID: tenant},
		{Area: ports.SOPUploads, TenantID: tenant, FileID: "../" + file},
		{Area: ports.SOPUploads, TenantID: strings.ToUpper(tenant), FileID: file},
	} {
		if _, err := store.PartLink(t.Context(), place, "upload", 1, 5, time.Minute); err == nil {
			t.Errorf("%+v got a link", place)
		}
	}
}

func TestALinkIsForOnePartOfOneFile(t *testing.T) {
	store, err := FromSettings(settings(nil))
	if err != nil {
		t.Fatal(err)
	}
	place := ports.FilePlace{Area: ports.SOPUploads, TenantID: tenant, FileID: file}
	text, err := store.PartLink(t.Context(), place, "upload", 2, 5, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	link, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if link.Host != "localhost:8333" || link.Path != "/sop-uploads/"+tenant+"/sops/"+file {
		t.Errorf("the link goes to %s%s", link.Host, link.Path)
	}
	for name, want := range map[string]string{
		"uploadId": "upload", "partNumber": "2", "X-Amz-Expires": "900", "X-Amz-SignedHeaders": "content-length;host",
	} {
		if got := link.Query().Get(name); got != want {
			t.Errorf("%s is %q, not %q", name, got, want)
		}
	}
	if strings.Contains(text, "synthetic-secret") {
		t.Error("the link shows the secret key")
	}
	for _, wrong := range []struct {
		upload string
		number int
		size   int64
		time   time.Duration
	}{{"", 1, 5, time.Minute}, {"u", 0, 5, time.Minute}, {"u", 10_001, 5, time.Minute}, {"u", 1, 0, time.Minute}, {"u", 1, 5, 0}} {
		if _, err := store.PartLink(t.Context(), place, wrong.upload, wrong.number, wrong.size, wrong.time); err == nil {
			t.Errorf("%+v got a link", wrong)
		}
	}
}
