package s3sign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds S3-compatible object storage parameters.
type Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

// ConfigFromEnv loads S3 configuration with safe local defaults when unset.
func ConfigFromEnv() Config {
	ep := strings.TrimSpace(os.Getenv("S3_ENDPOINT"))
	if ep == "" {
		ep = "http://minio.erp-platform.svc.cluster.local:9000"
	}
	reg := strings.TrimSpace(os.Getenv("S3_REGION"))
	if reg == "" {
		reg = "ap-southeast-3"
	}
	bkt := strings.TrimSpace(os.Getenv("S3_BUCKET"))
	if bkt == "" {
		bkt = "erp-documents"
	}
	return Config{
		Endpoint:  strings.TrimRight(ep, "/"),
		Region:    reg,
		Bucket:    bkt,
		AccessKey: strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")),
		SecretKey: strings.TrimSpace(os.Getenv("S3_SECRET_KEY")),
	}
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}

func sha256Hex(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

// PresignURL produces an AWS Signature V4 presigned URL (GET or PUT).
// When S3 credentials are absent (dev/unit mode), returns an unsigned local-bucket URL.
func PresignURL(cfg Config, method, bucket, key string, expires time.Duration, now time.Time) (string, time.Time, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method != "GET" && method != "PUT" {
		return "", time.Time{}, fmt.Errorf("unsupported method %q", method)
	}
	if bucket == "" {
		bucket = cfg.Bucket
	}
	if bucket == "" {
		bucket = "erp-documents"
	}
	cleanKey := strings.TrimLeft(strings.TrimSpace(key), "/")
	if cleanKey == "" {
		return "", time.Time{}, fmt.Errorf("storage key is required")
	}
	if expires <= 0 || expires > 7*24*time.Hour {
		expires = 15 * time.Minute
	}
	expiresAt := now.UTC().Add(expires)

	base := strings.TrimRight(cfg.Endpoint, "/")
	if base == "" {
		base = "http://minio.erp-platform.svc.cluster.local:9000"
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return "", time.Time{}, err
	}
	objectPath := "/" + bucket + "/" + cleanKey
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		parsed.Path = objectPath
		q := parsed.Query()
		q.Set("X-ERP-Expires", strconv.FormatInt(expiresAt.Unix(), 10))
		parsed.RawQuery = q.Encode()
		return parsed.String(), expiresAt, nil
	}

	amzDate := now.UTC().Format("20060102T150405Z")
	dateStamp := now.UTC().Format("20060102")
	region := cfg.Region
	if region == "" {
		region = "ap-southeast-3"
	}
	scope := dateStamp + "/" + region + "/s3/aws4_request"

	q := url.Values{}
	q.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	q.Set("X-Amz-Credential", cfg.AccessKey+"/"+scope)
	q.Set("X-Amz-Date", amzDate)
	q.Set("X-Amz-Expires", strconv.FormatInt(int64(expires.Seconds()), 10))
	q.Set("X-Amz-SignedHeaders", "host")
	canonicalQuery := q.Encode()

	canonicalHeaders := "host:" + parsed.Host + "\n"
	canonicalRequest := strings.Join([]string{
		method,
		objectPath,
		canonicalQuery,
		canonicalHeaders,
		"host",
		"UNSIGNED-PAYLOAD",
	}, "\n")

	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		sha256Hex(canonicalRequest),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+cfg.SecretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	parsed.Path = objectPath
	parsed.RawQuery = canonicalQuery + "&X-Amz-Signature=" + signature
	return parsed.String(), expiresAt, nil
}
