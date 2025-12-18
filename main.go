package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"syscall"
	"time"
)

type LockManager struct {
	file     *os.File
	filename string
}

func NewLockManager(filename string) (*LockManager, error) {
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open lock file: %w", err)
	}

	return &LockManager{
		file:     file,
		filename: filename,
	}, nil
}

func (lm *LockManager) AcquireWriteLock() error {
	lock := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: io.SeekStart,
		Start:  0,
		Len:    0,
	}

	if err := syscall.FcntlFlock(lm.file.Fd(), syscall.F_SETLK, &lock); err != nil {
		return fmt.Errorf("failed to acquire write lock: %w", err)
	}

	fmt.Printf("[%s] Write lock acquired on %s\n", time.Now().Format("15:04:05"), lm.filename)
	return nil
}

func (lm *LockManager) AcquireWriteLockBlocking() error {
	lock := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: io.SeekStart,
		Start:  0,
		Len:    0,
	}

	fmt.Printf("[%s] Waiting for write lock on %s\n", time.Now().Format("15:04:05"), lm.filename)
	if err := syscall.FcntlFlock(lm.file.Fd(), syscall.F_SETLK, &lock); err != nil {
		return fmt.Errorf("failed to acquire write lock: %w", err)
	}

	fmt.Printf("[%s] Write lock acquired on %s\n", time.Now().Format("15:04:05"), lm.filename)
	return nil
}

func (lm *LockManager) AcquireReadLock() error {
	lock := syscall.Flock_t{
		Type:   syscall.F_RDLCK,
		Whence: io.SeekStart,
		Start:  0,
		Len:    0,
	}

	if err := syscall.FcntlFlock(lm.file.Fd(), syscall.F_SETLK, &lock); err != nil {
		return fmt.Errorf("failed to acquire read lock: %w", err)
	}

	fmt.Printf("[%s] Read lock acquired on %s\n", time.Now().Format("15:04:05"), lm.filename)
	return nil
}

func (lm *LockManager) ReleaseLock() error {
	lock := syscall.Flock_t{
		Type:   syscall.F_UNLCK,
		Whence: io.SeekStart,
		Start:  0,
		Len:    0,
	}

	if err := syscall.FcntlFlock(lm.file.Fd(), syscall.F_SETLK, &lock); err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}

	fmt.Printf("[%s] Lock released on %s\n", time.Now().Format("15:04:05"), lm.filename)
	return nil
}

func (lm *LockManager) Close() error {
	return lm.file.Close()
}

func (lm *LockManager) WriteData(data string) error {
	if _, err := lm.file.Seek(0, io.SeekEnd); err != nil {
		return fmt.Errorf("failed to seek: %w", err)
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] %s\n", timestamp, data)

	if _, err := lm.file.WriteString(line); err != nil {
		return fmt.Errorf("failed to write: %w", err)
	}

	return lm.file.Sync()
}

func (lm *LockManager) ReadData() (string, error) {
	if _, err := lm.file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("failed to seek: %w", err)
	}

	data, err := io.ReadAll(lm.file)
	if err != nil {
		return "", fmt.Errorf("failed to read: %w", err)
	}

	return string(data), nil
}

func main() {
	fmt.Println("=== Example 1: Basic Lock Usage ===")
	lm, err := NewLockManager("my_file.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer lm.Close()

	if err := lm.AcquireWriteLock(); err != nil {
		log.Fatal(err)
	}

	if err := lm.WriteData("Process 1 writing data"); err != nil {
		log.Fatal(err)
	}

	time.Sleep(3 * time.Second) // Simulate work

	if err := lm.ReleaseLock(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== Example 2: Read lock ===")
	if err := lm.AcquireReadLock(); err != nil {
		log.Fatal(err)
	}

	data, err := lm.ReadData()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("File contents:\n%s\n", data)

	if err := lm.ReleaseLock(); err != nil {
		log.Fatal(err)
	}
}
