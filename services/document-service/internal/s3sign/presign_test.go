package s3sign

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPresignURLSigV4Deterministic(t *testing.T) {
	cfg := Config{
		Endpoint:  "https://s3.ap-southeast-3.amazonaws.com",
		Region:    "ap-southeast-3",
		Bucket:    "erp-documents",
		AccessKey: "AKIAEXAMPLE123",
		SecretKey: "secret-key-example",
	}
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	u, exp, err := PresignURL(cfg, "GET", "", "org-1/inv-001.pdf", 15*time.Minute, now)
	if err != nil {
		t.Fatalf("PresignURL GET: %v", err)
	}
	if !exp.Equal(now.Add(15 * time.Minute)) {
		t.Fatalf("unexpected expiry %v", exp)
	}
	parsed, err := url.Parse(u)
	if err != nil {
		t.Fatalf("parse presigned URL: %v", err)
	}
	q := parsed.Query()
	if q.Get("X-Amz-Algorithm") != "AWS4-HMAC-SHA256" || q.Get("X-Amz-Expires") != "900" || len(q.Get("X-Amz-Signature")) != 64 {
		t.Fatalf("unexpected SigV4 query params: %v", q)
	}

	u2, _, _ := PresignURL(cfg, "GET", "", "org-1/inv-001.pdf", 15*time.Minute, now)
	if u != u2 {
		t.Fatalf("SigV4 signature should be deterministic for fixed timestamp")
	}

	devCfg := Config{Endpoint: "http://minio:9000", Bucket: "erp-documents"}
	devURL, _, err := PresignURL(devCfg, "PUT", "", "org-1/upload.pdf", 10*time.Minute, now)
	if err != nil || !strings.Contains(devURL, "/erp-documents/org-1/upload.pdf") {
		t.Fatalf("dev presign failed: url=%q err=%v", devURL, err)
	}
}
