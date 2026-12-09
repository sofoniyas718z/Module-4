package user

import "testing"

func TestPasswordHashing(t *testing.T) {
	password := "secret123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == password {
		t.Fatal("password should not be stored as plain text")
	}

	if !CheckPassword(password, hash) {
		t.Fatal("correct password was rejected")
	}

	if CheckPassword("wrongpassword", hash) {
		t.Fatal("incorrect password was accepted")
	}
}

func TestMemoryStore(t *testing.T) {
	store := NewMemoryStore()

	u := User{
		ID:    "user-1",
		Phone: "0911000000",
		Role:  RoleCustomer,
	}

	store.Add(u)

	found, ok := store.GetByID("user-1")
	if !ok || found.Phone != u.Phone {
		t.Fatal("could not retrieve user by ID")
	}

	found, ok = store.GetByPhone("0911000000")
	if !ok || found.ID != u.ID {
		t.Fatal("could not retrieve user by phone")
	}
}
