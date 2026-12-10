package platform

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

const defaultDevPIIKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func decodeAES256Key(raw string, isProd bool) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if isProd && strings.EqualFold(raw, defaultDevPIIKeyHex) {
		return nil, errors.New("PII_ENCRYPTION_KEY must not use default dev key in production")
	}
	if len(raw) == 64 {
		if b, err := hex.DecodeString(raw); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	if len(raw) == 32 {
		return []byte(raw), nil
	}
	if isProd {
		return nil, errors.New("PII_ENCRYPTION_KEY in production must be a 32-byte key (64-char hex, 44-char base64, or 32-byte raw)")
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:], nil
}

// LoadPIIKey reads a 32-byte AES-256 key from PII_ENCRYPTION_KEY (64-char hex, base64, or 32-byte raw).
// Uses an explicit dev key only when PII_ENCRYPTION_KEY is unset and APP_ENV != production.
func LoadPIIKey() ([]byte, error) {
	isProd := strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
	raw := strings.TrimSpace(os.Getenv("PII_ENCRYPTION_KEY"))
	if raw == "" {
		if isProd {
			return nil, errors.New("PII_ENCRYPTION_KEY is required in production")
		}
		log.Println("WARN: PII_ENCRYPTION_KEY unset; using ephemeral dev AES-256 key")
		b, _ := hex.DecodeString(defaultDevPIIKeyHex)
		return b, nil
	}
	return decodeAES256Key(raw, isProd)
}

// PIIKeyring supports versioned AES-256-GCM keys (PII_ENCRYPTION_KEY_V1..V9 and
// PII_ENCRYPTION_KEY_PREVIOUS) for zero-downtime key rotation.
type PIIKeyring struct {
	CurrentVersion int32
	Keys           map[int32][]byte
	PreviousKey    []byte
}

// LoadPIIKeyring loads the active key, optional PII_ENCRYPTION_KEY_PREVIOUS,
// and any versioned keys (PII_ENCRYPTION_KEY_V1..V9).
func LoadPIIKeyring() (*PIIKeyring, error) {
	isProd := strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
	baseKey, err := LoadPIIKey()
	if err != nil {
		return nil, err
	}
	curVer := int32(1)
	if vRaw := strings.TrimSpace(os.Getenv("PII_ENCRYPTION_KEY_CURRENT_VERSION")); vRaw != "" {
		if n, err := strconv.ParseInt(vRaw, 10, 32); err == nil && n > 0 {
			curVer = int32(n)
		}
	}
	kr := &PIIKeyring{
		CurrentVersion: curVer,
		Keys:           map[int32][]byte{1: baseKey, curVer: baseKey},
	}
	if prevRaw := strings.TrimSpace(os.Getenv("PII_ENCRYPTION_KEY_PREVIOUS")); prevRaw != "" {
		k, err := decodeAES256Key(prevRaw, isProd)
		if err != nil {
			return nil, err
		}
		kr.PreviousKey = k
	}
	for v := int32(1); v <= 9; v++ {
		envName := "PII_ENCRYPTION_KEY_V" + strconv.Itoa(int(v))
		if raw := strings.TrimSpace(os.Getenv(envName)); raw != "" {
			k, err := decodeAES256Key(raw, isProd)
			if err != nil {
				return nil, err
			}
			kr.Keys[v] = k
		}
	}
	// Keep CurrentVersion bound to PII_ENCRYPTION_KEY when PII_ENCRYPTION_KEY_V<cur> is absent.
	kr.Keys[curVer] = baseKey
	if _, ok := kr.Keys[curVer]; !ok {
		kr.Keys[curVer] = baseKey
	}
	return kr, nil
}

// CurrentVersionTag returns the persisted key-version marker (e.g. "v1", "v2").
func (kr *PIIKeyring) CurrentVersionTag() string {
	if kr == nil || kr.CurrentVersion <= 0 {
		return "v1"
	}
	return "v" + strconv.Itoa(int(kr.CurrentVersion))
}

func parseKeyVersionHint(hint string) int32 {
	s := strings.TrimSpace(strings.ToLower(hint))
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return 0
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil || n <= 0 {
		return 0
	}
	return int32(n)
}

func (kr *PIIKeyring) orderedCandidateKeys(versionHint string) [][]byte {
	if kr == nil {
		return nil
	}
	var out [][]byte
	seen := make(map[string]bool)
	add := func(k []byte) {
		if len(k) != 32 {
			return
		}
		sig := string(k)
		if !seen[sig] {
			seen[sig] = true
			out = append(out, k)
		}
	}
	if hv := parseKeyVersionHint(versionHint); hv > 0 {
		if k, ok := kr.Keys[hv]; ok {
			add(k)
		}
	}
	if k, ok := kr.Keys[kr.CurrentVersion]; ok {
		add(k)
	}
	vers := make([]int, 0, len(kr.Keys))
	for v := range kr.Keys {
		vers = append(vers, int(v))
	}
	sort.Ints(vers)
	for _, v := range vers {
		add(kr.Keys[int32(v)])
	}
	add(kr.PreviousKey)
	return out
}

// EncryptField encrypts plaintext with the active keyring version.
func (kr *PIIKeyring) EncryptField(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	var ver int32
	if kr != nil {
		ver = kr.CurrentVersion
	}
	key, err := kr.KeyFor(ver)
	if err != nil {
		return "", err
	}
	return EncryptField(key, plaintext)
}

// DecryptField decrypts ciphertext, trying versionHint, active key, sorted keyring
// versions, and PII_ENCRYPTION_KEY_PREVIOUS so rotated data remains readable.
func (kr *PIIKeyring) DecryptField(versionHint, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	candidates := kr.orderedCandidateKeys(versionHint)
	if len(candidates) == 0 {
		return "", errors.New("pii keyring not initialized")
	}
	var lastErr error
	for _, k := range candidates {
		pt, err := DecryptField(k, encoded)
		if err == nil {
			return pt, nil
		}
		lastErr = err
	}
	return "", lastErr
}

// HashLookup computes the blind-index HMAC-SHA256 using the active keyring key.
func (kr *PIIKeyring) HashLookup(value string) string {
	var ver int32
	if kr != nil {
		ver = kr.CurrentVersion
	}
	key, err := kr.KeyFor(ver)
	if err != nil {
		return ""
	}
	return HashLookup(key, value)
}

// HashLookupCandidates returns unique blind-index hashes ordered from active key
// through older keyring versions and PreviousKey for zero-downtime NIK lookups.
func (kr *PIIKeyring) HashLookupCandidates(value string) []string {
	keys := kr.orderedCandidateKeys("")
	out := make([]string, 0, len(keys))
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		h := HashLookup(k, value)
		if h != "" && !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

// KeyFor returns the key for version (falling back to CurrentVersion if version <= 0).
func (kr *PIIKeyring) KeyFor(version int32) ([]byte, error) {
	if kr == nil || len(kr.Keys) == 0 {
		return nil, errors.New("pii keyring not initialized")
	}
	if version <= 0 {
		version = kr.CurrentVersion
	}
	if k, ok := kr.Keys[version]; ok && len(k) == 32 {
		return k, nil
	}
	if k, ok := kr.Keys[kr.CurrentVersion]; ok && len(k) == 32 {
		return k, nil
	}
	return nil, errors.New("pii encryption key version not found")
}

// EncryptField encrypts plaintext using AES-256-GCM and encodes as base64.
func EncryptField(key []byte, plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptField decrypts a base64 AES-256-GCM field payload.
func DecryptField(key []byte, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// HashLookup computes a keyed HMAC-SHA256 hex digest for blind-index PII lookups (e.g. national_id_hash).
func HashLookup(key []byte, value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(trimmed))
	return hex.EncodeToString(mac.Sum(nil))
}

// MaskNationalID leaves only the last 4 digits readable for response DTOs.
func MaskNationalID(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	return strings.Repeat("*", len(s)-4) + s[len(s)-4:]
}

