//go:build test && unittest

package s3

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	"github.com/stretchr/testify/require"

	"github.com/sdsc-ordes/modos-rs/components/kms/pkg/storage/types"
)

func TestS3(t *testing.T) {
	RunSpecs(t, "storage s3")
}

var _ = Describe("NewCredentials", func() {
	It("fails without valid permissions", func() {
		for _, perms := range []types.BucketPermissions{
			nil,
			{},
			{{Path: "bucket-a/../*", Permissions: []types.Permission{types.PermissionRead}}},
		} {
			creds, err := (&Client{}).NewCredentials(context.Background(), perms, time.Hour)
			require.ErrorContains(GinkgoT(), err, "No valid bucket permissions")
			require.Nil(GinkgoT(), creds)
		}
	})
})
