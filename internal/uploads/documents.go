//lint:file-ignore U1000 Some code in this file is used later

package uploads

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Keyring interface {
	Encrypt([]byte) (string, error)
	Decrypt(string) ([]byte, error)
}

type StoredDocument struct {
	ContentType string
	StoragePath string
}

func StoreDocument(
	contents []byte,
	uploadDirectory string,
	encryptionKeyring Keyring,
) (StoredDocument, bool, error) {
	// Detect and validate the document type before creating anything.
	contentType, extension, supported := detectDocumentType(contents)
	if !supported {
		return StoredDocument{}, false, nil
	}

	storedContents, encrypted, err := encryptDocument(contents, encryptionKeyring)
	if err != nil {
		return StoredDocument{}, false, err
	}

	if err := os.MkdirAll(uploadDirectory, 0o755); err != nil {
		return StoredDocument{}, false, fmt.Errorf("create upload directory: %w", err)
	}

	// Generate a unique filename using a server-generated UUID.
	filename, err := generateUUID()
	if err != nil {
		return StoredDocument{}, false, fmt.Errorf("generate document UUID: %w", err)
	}

	storagePath := filepath.Join(uploadDirectory, filename+extension)

	// Preserve the original extension and indicate encryption separately.
	if encrypted {
		storagePath += ".enc"
	}

	if err := writeDocument(storagePath, storedContents, encrypted); err != nil {
		return StoredDocument{}, false, err
	}

	return StoredDocument{
		ContentType: contentType,
		StoragePath: storagePath,
	}, true, nil
}

// generateUUID creates a UUID v4 using the standard library.
func generateUUID() (string, error) {
	uuid := make([]byte, 16)

	if _, err := rand.Read(uuid); err != nil {
		return "", err
	}

	// Set UUID version to 4.
	uuid[6] = (uuid[6] & 0x0f) | 0x40

	// Set UUID variant to RFC 4122.
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	encoded := make([]byte, 32)
	hex.Encode(encoded, uuid)

	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		encoded[0:8],
		encoded[8:12],
		encoded[12:16],
		encoded[16:20],
		encoded[20:32],
	), nil
}

func detectDocumentType(contents []byte) (string, string, bool) {
	if len(contents) >= 5 && string(contents[:5]) == "%PDF-" {
		return "application/pdf", ".pdf", true
	}

	if len(contents) >= 3 &&
		contents[0] == 0xff &&
		contents[1] == 0xd8 &&
		contents[2] == 0xff {
		return "image/jpeg", ".jpg", true
	}

	if len(contents) >= 8 &&
		string(contents[:8]) == "\x89PNG\r\n\x1a\n" {
		return "image/png", ".png", true
	}

	if len(contents) >= 12 &&
		string(contents[:4]) == "RIFF" &&
		string(contents[8:12]) == "WEBP" {
		return "image/webp", ".webp", true
	}

	return "", "", false
}

func encryptDocument(contents []byte, _ Keyring) (string, bool, error) {
	return string(contents), false, nil
}

func decryptDocument(storedContents string, _ Keyring) ([]byte, error) {
	return []byte(storedContents), nil
}

func writeDocument(storagePath, storedContents string, encrypted bool) error {
	fileMode := os.FileMode(0o644)
	fileFlags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	if encrypted {
		fileMode = 0o600
		fileFlags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}

	file, err := os.OpenFile(storagePath, fileFlags, fileMode)
	if err != nil {
		return fmt.Errorf("write tax document: %w", err)
	}

	_, writeErr := file.WriteString(storedContents)
	closeErr := file.Close()

	if writeErr != nil {
		_ = RemoveDocument(storagePath)
		return fmt.Errorf("write tax document: %w", writeErr)
	}

	if closeErr != nil {
		_ = RemoveDocument(storagePath)
		return fmt.Errorf("write tax document: %w", closeErr)
	}

	return nil
}

func ReadDocument(storagePath string, encryptionKeyring Keyring) ([]byte, error) {
	storedContents, err := os.ReadFile(storagePath)
	if err != nil {
		return nil, fmt.Errorf("read tax document: %w", err)
	}

	return decryptDocument(string(storedContents), encryptionKeyring)
}

func RemoveDocument(storagePath string) error {
	if err := os.Remove(storagePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove tax document: %w", err)
	}

	return nil
}