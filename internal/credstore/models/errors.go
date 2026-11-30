package credstoremodels

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// NotFoundError signals a 404 response from the Credential Store API.
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("credential %q not found", e.Name)
}

// IsNotFound returns true when err wraps a NotFoundError.
func IsNotFound(err error) bool {
	var nfe *NotFoundError
	return errors.As(err, &nfe)
}

// ForbiddenError signals a 403 response from the Credential Store API.
// Typically means the certificate used does not have permission to access the namespace.
type ForbiddenError struct {
	Description string
	TrackingID  string
}

func (e *ForbiddenError) Error() string {
	if e.Description != "" {
		return fmt.Sprintf("access forbidden: %s [trackingId: %s]", e.Description, e.TrackingID)
	}
	return "access forbidden: the certificate does not have permission to access this namespace"
}

// IsForbidden returns true when err wraps a ForbiddenError.
func IsForbidden(err error) bool {
	var fe *ForbiddenError
	return errors.As(err, &fe)
}

// KeyringIneligibleError signals a 405 response when a keyring cannot yet be deleted.
type KeyringIneligibleError struct {
	Detail string
}

func (e *KeyringIneligibleError) Error() string {
	if e.Detail != "" {
		return e.Detail
	}
	return "keyring cannot be deleted: must be disabled for at least 7 days first"
}

// IsKeyringIneligible returns true when err wraps a KeyringIneligibleError.
func IsKeyringIneligible(err error) bool {
	var kie *KeyringIneligibleError
	return errors.As(err, &kie)
}

type credstoreAPIError struct {
	ErrorCode        string `json:"errorCode"`
	ErrorCodeSnake   string `json:"error_code"`
	ErrorDescription string `json:"errorDescription"`
	TrackingID       string `json:"trackingId"`
}

func (e *credstoreAPIError) code() string {
	if e.ErrorCode != "" {
		return e.ErrorCode
	}
	return e.ErrorCodeSnake
}

type credstoreHTTPError struct {
	StatusCode  int
	Code        string
	Description string
	TrackingID  string
}

func (e *credstoreHTTPError) Error() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Credential Store API error %d", e.StatusCode)
	if e.Code != "" {
		fmt.Fprintf(&sb, " (%s)", e.Code)
	}
	if e.Description != "" {
		fmt.Fprintf(&sb, ": %s", e.Description)
	}
	if e.TrackingID != "" {
		fmt.Fprintf(&sb, " [trackingId: %s]", e.TrackingID)
	}
	return sb.String()
}

// CheckAPIResponse inspects an HTTP response and returns a typed error for non-2xx status codes.
func CheckAPIResponse(resp *http.Response, name string) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)

	var parsed credstoreAPIError
	_ = json.Unmarshal(body, &parsed)

	if resp.StatusCode == http.StatusForbidden {
		return &ForbiddenError{
			Description: parsed.ErrorDescription,
			TrackingID:  parsed.TrackingID,
		}
	}

	if resp.StatusCode == http.StatusNotFound || parsed.code() == "credential_not_found" {
		return &NotFoundError{Name: name}
	}

	if resp.StatusCode == http.StatusMethodNotAllowed || parsed.code() == "keyring_ineligible_for_deletion" {
		desc := parsed.ErrorDescription
		if desc == "" {
			desc = "keyring cannot be deleted: must be disabled for at least 7 days first"
		}
		return &KeyringIneligibleError{Detail: desc}
	}

	return &credstoreHTTPError{
		StatusCode:  resp.StatusCode,
		Code:        parsed.code(),
		Description: parsed.ErrorDescription,
		TrackingID:  parsed.TrackingID,
	}
}
