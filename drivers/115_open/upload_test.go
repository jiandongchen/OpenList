package _115_open

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

func TestRetryExpiredTokenRefreshesExpiredCredentials(t *testing.T) {
	for _, code := range []string{"SecurityTokenExpired", "InvalidAccessKeyId"} {
		t.Run(code, func(t *testing.T) {
			refreshes, calls := 0, 0
			err := retryExpiredToken(
				func() error { refreshes++; return nil },
				func() error {
					calls++
					if calls == 1 {
						return oss.ServiceError{Code: code, StatusCode: 403}
					}
					return nil
				},
			)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if refreshes != 1 || calls != 2 {
				t.Fatalf("refreshes=%d calls=%d, want 1 and 2", refreshes, calls)
			}
		})
	}
}

func TestRetryExpiredTokenRecognizesWrappedServiceError(t *testing.T) {
	refreshes, calls := 0, 0
	err := retryExpiredToken(
		func() error { refreshes++; return nil },
		func() error {
			calls++
			if calls == 1 {
				return fmt.Errorf("upload part: %w", oss.ServiceError{Code: "InvalidAccessKeyId", StatusCode: 403})
			}
			return nil
		},
	)
	if err != nil || refreshes != 1 || calls != 2 {
		t.Fatalf("err=%v refreshes=%d calls=%d", err, refreshes, calls)
	}
}

func TestRetryExpiredTokenRefreshesAtMostOnce(t *testing.T) {
	refreshes, calls := 0, 0
	err := retryExpiredToken(
		func() error { refreshes++; return nil },
		func() error {
			calls++
			return oss.ServiceError{Code: "InvalidAccessKeyId", StatusCode: 403}
		},
	)
	var serviceErr oss.ServiceError
	if !errors.As(err, &serviceErr) || serviceErr.Code != "InvalidAccessKeyId" {
		t.Fatalf("want the persistent InvalidAccessKeyId error, got %v", err)
	}
	if refreshes != 1 || calls != 2 {
		t.Fatalf("refreshes=%d calls=%d, want 1 and 2", refreshes, calls)
	}
}

func TestRetryExpiredTokenIgnoresOtherErrors(t *testing.T) {
	for _, opErr := range []error{
		oss.ServiceError{Code: "AccessDenied", StatusCode: 403},
		errors.New("connection reset"),
	} {
		refreshes, calls := 0, 0
		err := retryExpiredToken(
			func() error { refreshes++; return nil },
			func() error { calls++; return opErr },
		)
		if !errors.Is(err, opErr) {
			t.Fatalf("want %v, got %v", opErr, err)
		}
		if refreshes != 0 || calls != 1 {
			t.Fatalf("%v: refreshes=%d calls=%d, want 0 and 1", opErr, refreshes, calls)
		}
	}
}

func TestRetryExpiredTokenReturnsRefreshError(t *testing.T) {
	refreshErr := errors.New("get upload token failed")
	calls := 0
	err := retryExpiredToken(
		func() error { return refreshErr },
		func() error {
			calls++
			return oss.ServiceError{Code: "InvalidAccessKeyId", StatusCode: 403}
		},
	)
	if !errors.Is(err, refreshErr) {
		t.Fatalf("want refresh error, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d, want 1", calls)
	}
}
