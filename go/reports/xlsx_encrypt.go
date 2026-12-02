package reports

import (
	"errors"
	"fmt"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"
)

// maxPasswordUnits is the longest password Office accepts, counted in UTF-16 code units.
const maxPasswordUnits = 255

// ErrPasswordTooLong is wrapped by the error returned for a password longer than 255 UTF-16 code units, the limit
// Microsoft Office enforces. It is returned before anything is rendered or written.
var ErrPasswordTooLong = errors.New("reports: password is too long")

// checkPassword fails with ErrPasswordTooLong when password has more than 255 UTF-16 code units. The message names the
// length and never the password.
func checkPassword(password string) error {
	units := len(utf16.Encode([]rune(password)))
	if units > maxPasswordUnits {
		return fmt.Errorf("%w: %d UTF-16 units, the maximum is %d", ErrPasswordTooLong, units, maxPasswordUnits)
	}

	return nil
}

// encryptWorkbook protects the xlsx bytes in raw with Office encryption and returns the encrypted container. An empty
// password returns raw unchanged: no encryption. A password longer than 255 UTF-16 code units fails with
// ErrPasswordTooLong. The password is never logged and never part of an error.
//
// This is the only place that knows the scheme, and the Go and Python engines do not use the same one. Go writes
// ECMA-376 Standard encryption (AES-128 with SHA-1), which is what excelize implements. Python writes ECMA-376 Agile
// encryption (AES-256 with SHA-512) through msoffcrypto-tool. Each engine opens the files of the other.
func encryptWorkbook(raw []byte, password string) ([]byte, error) {
	if password == "" {
		return raw, nil
	}

	if err := checkPassword(password); err != nil {
		return nil, err
	}

	out, err := excelize.Encrypt(raw, &excelize.Options{Password: password})
	if err != nil {
		return nil, fmt.Errorf("encrypt workbook: %w", err)
	}

	return out, nil
}
