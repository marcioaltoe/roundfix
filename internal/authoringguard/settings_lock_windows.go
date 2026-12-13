package authoringguard

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func lockSettingsRoot(root *os.Root) (func(), error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, errors.New("open settings root for locking")
	}
	defer f.Close()
	// FILE_ID_INFO uses the full ReFS identifier. Do not fall back to a path
	// or a truncated ID: every alias and session must choose the same mutex.
	// Unsupported filesystems refuse writes rather than lose exclusion.
	var identity struct {
		Volume uint64
		ID     [16]byte
	}
	if err := windows.GetFileInformationByHandleEx(windows.Handle(f.Fd()), windows.FileIdInfo,
		(*byte)(unsafe.Pointer(&identity)), uint32(unsafe.Sizeof(identity))); err != nil {
		return nil, fmt.Errorf("identify settings root for locking: %w", err)
	}
	name, err := windows.UTF16PtrFromString(fmt.Sprintf(`Global\Roundfix.SettingsRoot.FileIdInfo.%016x.%x`, identity.Volume, identity.ID))
	if err != nil {
		return nil, fmt.Errorf("encode settings mutex name: %w", err)
	}
	// Zero flags means no initial ownership, including when we create it.
	mutex, err := windows.CreateMutexEx(nil, name, 0, windows.SYNCHRONIZE|windows.MUTEX_MODIFY_STATE)
	if mutex == 0 || mutex == windows.InvalidHandle {
		return nil, fmt.Errorf("create settings mutex: invalid handle (%v)", err)
	}
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return nil, errors.Join(fmt.Errorf("open settings mutex: %w", err), windows.CloseHandle(mutex))
	}
	// Ownership is per OS thread, not per handle or goroutine. Pin through
	// release, even for a preexisting mutex; creation alone acquired nothing.
	runtime.LockOSThread()
	result, err := windows.WaitForSingleObject(mutex, 0)
	if err == nil && result == windows.WAIT_OBJECT_0 {
		return func() {
			_ = windows.ReleaseMutex(mutex)
			_ = windows.CloseHandle(mutex)
			runtime.UnlockOSThread()
		}, nil
	}
	if result == windows.WAIT_ABANDONED {
		// An abandoned wait grants ownership. Release it and refuse this write;
		// never publish based on a snapshot from before the previous owner died.
		err = errors.Join(errors.New("settings mutex abandoned; retry with a fresh plan"), windows.ReleaseMutex(mutex))
	} else if err != nil {
		err = fmt.Errorf("wait for settings mutex: %w", err)
	} else if result == uint32(windows.WAIT_TIMEOUT) {
		err = errors.New("settings mutex is held by another writer")
	} else {
		err = fmt.Errorf("unexpected settings mutex wait result: %d", result)
	}
	err = errors.Join(err, windows.CloseHandle(mutex))
	runtime.UnlockOSThread()
	return nil, err
}
