// Programme d'essai de TestRun_RealDocker_OpenByHandleAtRefuse, lancé dans le
// conteneur jetable à la place de restic : il dit si open_by_handle_at y est
// permis, sur le dossier du dépôt.
package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func main() {
	const dir = "/depot"
	handle, _, err := unix.NameToHandleAt(unix.AT_FDCWD, dir, 0)
	if err != nil {
		fmt.Println("name_to_handle_at :", err)
		os.Exit(2)
	}
	mount, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		fmt.Println("open :", err)
		os.Exit(2)
	}
	fd, err := unix.OpenByHandleAt(mount, handle, unix.O_RDONLY)
	switch {
	case errors.Is(err, unix.EPERM):
		fmt.Println("refusé")
		os.Exit(1)
	case err != nil:
		fmt.Println("open_by_handle_at :", err)
		os.Exit(2)
	}
	_ = unix.Close(fd)
	fmt.Println("permis")
}
