package main

import (
	"os"
	"path"

	"github.com/k1LoW/errors"
	"golang.org/x/sys/unix"
)

// rootfs設定
type RootfsConfig struct {
	// ルートファイルシステムのパス
	RootfsPath string `json:"rootfs_path"`
}

func SetupRootfs(c RootfsConfig) error {
	//
	// chroot
	//
	// if err := unix.Chroot(c.RootfsPath); err != nil {
	// 	return errors.WithStack(err)
	// }
	// if err := os.Chdir("/"); err != nil {
	// 	return errors.WithStack(err)
	// }

	//
	// pivot_root
	//
	if err := unix.Mount("", "/", "", unix.MS_REC|unix.MS_SLAVE, ""); err != nil {
		return errors.WithStack(err)
	}

	oldPath := path.Join(c.RootfsPath, ".put_old")

	if err := os.MkdirAll(oldPath, 0755); err != nil {
		return errors.WithStack(err)
	}

	if err := unix.Mount(c.RootfsPath, c.RootfsPath, "", unix.MS_BIND, ""); err != nil {
		return errors.WithStack(err)
	}

	if err := unix.PivotRoot(c.RootfsPath, oldPath); err != nil {
		return errors.WithStack(err)
	}

	if err := unix.Unmount("/.put_old", unix.MNT_DETACH); err != nil {
		return errors.WithStack(err)
	}
	if err := os.Chdir("/"); err != nil {
		return errors.WithStack(err)
	}
	return nil
}
