package utils

import (
    "crypto/rand"
    "fmt"
    
    "math/big"
    "os"
    "time"

    sendgrid "github.com/sendgrid/sendgrid-go"
    "github.com/sendgrid/sendgrid-go/helpers/mail"
     twilio "github.com/twilio/twilio-go"
    openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

// GenerateOTP generates a numeric OTP of length n (secure).
// so basically rand.int generate random number , rand.reader ensure that each time different number should come and big.NewInt(10) tells to generate between 0 to 9
// 
// // // // and number which is generated are stored as ASCII value in computer so we need to convert the integer generated to ASCII code num.Int64() convert value into integer (though i dont understand why since it is already a integer) byte("0") is actually ASCII value of character '0' is 48 menas in memory it is stored as 48 so suppose number generated is 7 so we do 48+7=55 so charater '7' will be stored as 55 in memory 

func GenerateOTP(n int) (string, error) {
    if n <= 0 {
        n = 6
    }
    otp := make([]byte, n)
    for i := 0; i < n; i++ {
        num, err := rand.Int(rand.Reader, big.NewInt(10))
        if err != nil {
            return "", err
        }
        otp[i] = byte('0') + byte(num.Int64())
    }
    return string(otp), nil
}

// ✅ Updated: SendEmail with SendGrid
func SendEmail(to, subject, message string) error {
    from := mail.NewEmail("AnimeCommunity", os.Getenv("SENDGRID_SENDER"))
    toEmail := mail.NewEmail("User", to)

    plainTextContent := message
    htmlContent := "<strong>" + message + "</strong>"

    msg := mail.NewSingleEmail(from, subject, toEmail, plainTextContent, htmlContent)
    client := sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY"))

    response, err := client.Send(msg)
    if err != nil {
        return err
    }

    if response.StatusCode >= 400 {
        return fmt.Errorf("sendgrid error: %v", response.Body)
    }

    return nil
}

// Still dummy until we hook Twilio
func SendSMS(phone, message string) error {
    accountSid := os.Getenv("TWILIO_ACCOUNT_SID")
    authToken := os.Getenv("TWILIO_AUTH_TOKEN")
    fromPhone := os.Getenv("TWILIO_PHONE_NUMBER") // your Twilio phone number

    client := twilio.NewRestClientWithParams(twilio.ClientParams{
        Username: accountSid,
        Password: authToken,
    })

    params := &openapi.CreateMessageParams{}
    params.SetTo(phone)
    params.SetFrom(fromPhone)
    params.SetBody(message)

    resp, err := client.Api.CreateMessage(params)
    if err != nil {
        return fmt.Errorf("failed to send SMS: %w", err)
    }

    fmt.Printf("SMS sent! SID: %s\n", *resp.Sid)
    return nil
}

// Short helper to format OTP expiry for messages
func OTPExpiryMinutes() time.Duration {
    return 10 * time.Minute
}
