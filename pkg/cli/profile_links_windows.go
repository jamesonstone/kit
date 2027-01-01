package cli

import (
	"fmt"
	"os"
	"syscall"
)

func verifyProfileFileLinks(path string, info os.FileInfo) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return fmt.Errorf("profile artifact changed during inspection: %s", path)
	}
	var identity syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &identity); err != nil {
		return err
	}
	if identity.NumberOfLinks != 1 {
		return fmt.Errorf("profile artifact may not be hard-linked: %s", path)
	}
	return nil
}
