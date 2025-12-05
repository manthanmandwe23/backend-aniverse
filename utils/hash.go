package utils

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

// here we had done peppering
func HashPassword(password string) (string, error) {
	pepper := os.Getenv("BCRYPT_PEPPER")
	if pepper ==""{
		 return "", fmt.Errorf("BCRYPT_PEPPER not set in env")
	}
	peppered := password + pepper

	hash , err := bcrypt.GenerateFromPassword([]byte(peppered), 14)
	if err!=nil{
		return "", err
	}
	return string(hash), nil
}

// in above we we hashed the password, and here when user again try to login , so here we are comparing the password user typed and hashed password we have in database if both matched user already exist and password is correct, then give user its data

// utils/password.go (update CheckPasswordHash)
func CheckPasswordHash(password, hash string) bool {
    pepper := os.Getenv("BCRYPT_PEPPER")
    if pepper == "" {
        // Do not crash the process; log and return false
        // (caller should treat as auth failure)
        log.Println("warning: BCRYPT_PEPPER not set")
        return false
    }
    peppered := password + pepper
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(peppered))
    return err == nil
}


// here bool means whether the password is correct if yer true and if not then false 
func CheckAndRehashPassword(password, hash string) (bool, string , error) {
	pepper:= os.Getenv("BCRYPT_PEPPER")
	peppered := password + pepper
	if peppered == ""{
		log.Fatal("no value found")
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(peppered))

	// if the comparison fails (password is wrong), return:
    // false (password is incorrect)
    // "" (no new hash) means password is incorrect so hashing did not happen
    // err (the error that occurred)
	
	if err!=nil{
		return false, "" , err
	}
    
	costfactor, _ :=bcrypt.Cost([]byte(hash))
	if costfactor<14 {
		newhash, err :=HashPassword(password)
		if err!=nil{
			return true, "", err  //login OK, but no rehash(means dues to some issuse rehasing was required but can not be done there fore error)
		}
		return true, newhash, nil  //login OK, rehash required
	}

	return true,"", nil   //login OK, no rehash needed means it is already hashed using cost factor 14
}