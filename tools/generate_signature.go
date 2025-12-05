package main

import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
)

func main() {
    secret := "DOMPaE2uiohGtUs3kMvq4XkQ" // your .env secret
    body := `{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_test123","order_id":"order_RSHpbYRHw2UqXK","amount":19900}}}}`

    h := hmac.New(sha256.New, []byte(secret))
    h.Write([]byte(body))
    signature := hex.EncodeToString(h.Sum(nil))

    fmt.Println("✅ Your X-Razorpay-Signature value:")
    fmt.Println(signature)
}