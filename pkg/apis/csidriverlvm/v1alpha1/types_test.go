package v1alpha1

import (
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
)

var log = logr.New(logr.Discard().GetSink())

func TestConfig(t *testing.T) {

	tt := []struct {
		desc       string
		customData *CsiDriverLvmConfig
		valid      bool
	}{
		{
			desc: "test nil config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: nil,
				HostWritePath: nil,
			},
			valid: false,
		},
		{
			desc: "test devicePattern nil config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: nil,
				HostWritePath: new("/etc/lvm"),
			},
			valid: false,
		},
		{
			desc: "test hostWritePath nil config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("/dev/loop100"),
				HostWritePath: nil,
			},
			valid: false,
		},
		{
			desc: "test empty config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new(""),
				HostWritePath: new(""),
			},
			valid: false,
		},
		{
			desc: "test empty devicePattern config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new(""),
				HostWritePath: new("/etc/lvm"),
			},
			valid: false,
		},
		{
			desc: "test empty hostWritePath config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("/dev/loop1"),
				HostWritePath: new(""),
			},
			valid: false,
		},
		{
			desc: "test invalid devicePattern config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("[a-"),
				HostWritePath: new("/etc/lvm"),
			},
			valid: false,
		},
		{
			desc: "test not absolute hostWritePath config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("[a-z]"),
				HostWritePath: new("./etc/lvm"),
			},
			valid: false,
		},
		{
			desc: "test not absolute hostWritePath config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("[a-z]"),
				HostWritePath: new("etc/lvm"),
			},
			valid: false,
		},
		{
			desc: "test valid config",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("/dev/loop10[0,1]"),
				HostWritePath: new("/etc/lvm"),
			},
			valid: true,
		},
		{
			desc: "test valid config with encryption",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("/dev/loop10[0,1]"),
				HostWritePath: new("/etc/lvm"),
				Encryption: &EncryptionConfig{
					SecretRef: corev1.SecretReference{
						Name:      "csi-lvm-encryption-secret",
						Namespace: "default",
					},
				},
			},
			valid: true,
		},
		{
			desc: "test encryption missing secret name",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("/dev/loop10[0,1]"),
				HostWritePath: new("/etc/lvm"),
				Encryption: &EncryptionConfig{
					SecretRef: corev1.SecretReference{Namespace: "default"},
				},
			},
			valid: false,
		},
		{
			desc: "test encryption missing secret namespace",
			customData: &CsiDriverLvmConfig{
				DevicePattern: new("/dev/loop10[0,1]"),
				HostWritePath: new("/etc/lvm"),
				Encryption: &EncryptionConfig{
					SecretRef: corev1.SecretReference{Name: "csi-lvm-encryption-secret"},
				},
			},
			valid: false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			println(tc.desc)
			isConfigValid := tc.customData.IsValid(log)
			assert.Equal(t, tc.valid, isConfigValid)
		})
	}
}
