package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheDashboardIsTheHomePage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Dashboard")
}
