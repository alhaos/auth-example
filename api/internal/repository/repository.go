package repository

import "auth-example-api/model"

type Repo struct {
}

// CheckCredential fake function to chek credentials
func (r Repo) CheckCredential(user *model.User) bool {
	if user.Name == "test" && user.Password == "123456" {
		return true
	}
	return false
}
