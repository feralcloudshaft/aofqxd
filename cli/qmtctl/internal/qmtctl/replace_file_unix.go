// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package qmtctl

import "os"

func replaceFile(source, target string) error {
	return os.Rename(source, target)
}
