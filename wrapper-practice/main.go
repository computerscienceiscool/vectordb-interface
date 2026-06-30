package main

import "fmt"

// ========================================
// STEP 1: Define the interface we WANT
// ========================================

// Storage is the interface our app wants to use
type Storage interface {
	Save(key, value string) error
	Load(key string) (string, error)
}

// ========================================
// STEP 2: The "database" we're stuck with
// ========================================

// LegacyDB is some old database that doesn't match our interface
// (similar to how BoltDB has its own API)
type LegacyDB struct {
	data map[string]string
}

func NewLegacyDB() *LegacyDB {
	return &LegacyDB{data: make(map[string]string)}
}

// LegacyDB has its own weird method names (not Save/Load)
func (db *LegacyDB) StoreItem(k, v string) {
	fmt.Println("[LegacyDB] Storing:", k)
	db.data[k] = v
}

func (db *LegacyDB) RetrieveItem(k string) (string, bool) {
	fmt.Println("[LegacyDB] Retrieving:", k)
	val, exists := db.data[k]
	return val, exists
}

// ========================================
// STEP 3: YOUR JOB - Create the wrapper
// ========================================

// TODO: Create a struct called StorageWrapper that:
// 1. Holds a *LegacyDB inside it
// 2. Implements the Storage interface
type StorageWrapper struct {
	legacyDB *LegacyDB
}

func (sw *StorageWrapper) Save(key, value string) error {
	sw.legacyDB.StoreItem(key, value)
	return nil
}

// TODO: Implement Load() method
func (sw *StorageWrapper) Load(key string) (string, error) {
	val, exists := sw.legacyDB.RetrieveItem(key)
	if !exists {
		return "", fmt.Errorf("key not found: %s", key)
	}
	return val, nil
}

// ========================================
// STEP 4: App code that uses the interface
// ========================================

func SaveUser(storage Storage, name string) error {
	return storage.Save("user", name)
}

func GetUser(storage Storage) (string, error) {
	return storage.Load("user")
}

func main() {
	// Create the legacy database
	legacy := NewLegacyDB()

	// TODO: Wrap it in StorageWrapper
	wrapper := &StorageWrapper{legacyDB: legacy}

	// TODO: Pass wrapper to SaveUser and GetUser
	if err := SaveUser(wrapper, "Alice"); err != nil {
		fmt.Println("Error saving user:", err)
		return
	}
	user, err := GetUser(wrapper)
	if err != nil {
		fmt.Println("Error getting user:", err)
		return
	}
	fmt.Println("Retrieved user:", user)

	fmt.Println("Done!")
}
